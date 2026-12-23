package server

import (
	"log/slog"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"projectsphere/ent"
	entuser "projectsphere/ent/user"
	"projectsphere/internal/handler"
	"projectsphere/internal/middleware"
	"projectsphere/internal/repository"
	"projectsphere/internal/service"
)

// Deps are the things the router needs from the outside world.
type Deps struct {
	Logger    *slog.Logger
	DB        handler.Pinger
	Client    *ent.Client
	JWTSecret string
	// UploadDir is where attachment files are stored. Empty = a folder inside the OS temp dir.
	UploadDir string
	// MaxUploadBytes limits ONE uploaded file. 0 = default (10 MB).
	MaxUploadBytes int64
}

// NewRouter builds the Gin engine, global middleware and every route.
func NewRouter(d Deps) *gin.Engine {
	uploadDir := d.UploadDir
	if uploadDir == "" {
		uploadDir = filepath.Join(os.TempDir(), "projectsphere_uploads")
	}

	router := gin.New()
	_ = router.SetTrustedProxies(nil) // do not trust X-Forwarded-For from anyone

	router.Use(
		middleware.RequestID(),
		middleware.AccessLog(d.Logger),
		gin.Recovery(),
	)

	router.GET("/health", handler.NewHealthHandler(d.DB).Check)

	// ---- repositories (data layer) ----
	userRepo := repository.NewUserRepository(d.Client)
	tenantRepo := repository.NewTenantRepository(d.Client)
	projectRepo := repository.NewProjectRepository(d.Client)
	taskRepo := repository.NewTaskRepository(d.Client)
	commentRepo := repository.NewCommentRepository(d.Client)
	notificationRepo := repository.NewNotificationRepository(d.Client)
	auditRepo := repository.NewAuditRepository(d.Client)
	attachmentRepo := repository.NewAttachmentRepository(d.Client)

	// ---- services (business rules) ----
	auditService := service.NewAuditService(auditRepo)
	notificationService := service.NewNotificationService(notificationRepo)
	authService := service.NewAuthService(userRepo, d.JWTSecret)
	tenantService := service.NewTenantService(tenantRepo, auditService)
	userService := service.NewUserService(userRepo, auditService)
	passwords := handler.NewPasswordHandler(service.NewPasswordService(userRepo, auditService))
	projectService := service.NewProjectService(projectRepo, userRepo, notificationService, auditService)
	taskService := service.NewTaskService(taskRepo, userRepo, projectService, notificationService, auditService)
	commentService := service.NewCommentService(commentRepo, taskService, notificationService, auditService)
	attachmentService := service.NewAttachmentService(attachmentRepo, taskService, notificationService, auditService, uploadDir, d.MaxUploadBytes)
	dashboardService := service.NewDashboardService(taskRepo, projectRepo, userRepo, tenantRepo, auditService)

	platformService := service.NewPlatformService(repository.NewPlatformRepository(d.Client), auditService)
	supportAccessService := service.NewSupportAccessService(repository.NewSupportAccessRepository(d.Client), auditService)

	// ---- handlers (HTTP) ----
	platformHandler := handler.NewPlatformHandler(platformService)
	authHandler := handler.NewAuthHandler(authService)
	tenantHandler := handler.NewTenantHandler(tenantService)
	userHandler := handler.NewUserHandler(userService)
	projectHandler := handler.NewProjectHandler(projectService, taskService)
	taskHandler := handler.NewTaskHandler(taskService)
	commentHandler := handler.NewCommentHandler(commentService)
	notificationHandler := handler.NewNotificationHandler(notificationService)
	auditHandler := handler.NewAuditHandler(auditService)
	attachmentHandler := handler.NewAttachmentHandler(attachmentService, d.MaxUploadBytes)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)
	supportAccessHandler := handler.NewSupportAccessHandler(supportAccessService)

	authMW := middleware.Auth(d.JWTSecret, d.Client)

	_ = router.SetTrustedProxies([]string{"172.16.0.0/12"}) // the nginx container
	router.Use(middleware.Security())
	registerDocs(router)

	// ---- public / any logged-in user ----
	authGroup := router.Group("/auth")
	authGroup.POST("/login", middleware.LoginLimit(), authHandler.Login)
	authGroup.GET("/me", authMW, authHandler.Me)
	authGroup.POST("/logout", authMW, func(c *gin.Context) {
		c.Status(204)
	})

	// ---- Super Admin only (platform level, no tenant data) ----
	adminGroup := router.Group("/admin")
	adminGroup.Use(authMW, middleware.RequireRole(entuser.RoleSuperAdmin))
	adminGroup.POST("/tenants", platformHandler.RegistrationOpen, tenantHandler.Create)
	adminGroup.GET("/settings", platformHandler.Get)
	adminGroup.PUT("/settings", platformHandler.Update)
	adminGroup.GET("/tenants", tenantHandler.List)
	adminGroup.PATCH("/tenants/:id/status", tenantHandler.SetStatus)
	adminGroup.POST("/tenants/:id/admin-password", passwords.ResetOrgAdmin)
	adminGroup.GET("/activity", auditHandler.Platform)
	adminGroup.GET("/dashboard", dashboardHandler.Platform)
	adminGroup.GET("/tenants/:id/support-access", supportAccessHandler.AdminStatus)
	adminGroup.GET("/tenants/:id/support-view", supportAccessHandler.AdminView)

	// ---- tenant users only. The tenant id comes from the JWT, never from the request. ----
	orgAdmin := entuser.RoleOrgAdmin
	pm := entuser.RoleProjectManager
	member := entuser.RoleTeamMember
	tenantGroup := router.Group("")
	tenantGroup.Use(authMW, middleware.RequireRole(orgAdmin, pm, member))

	// users: Org Admin manages, Project Manager can look people up (to assign work)
	tenantGroup.GET("/organization", tenantHandler.Profile)
	tenantGroup.PATCH("/organization", middleware.RequireRole(orgAdmin), tenantHandler.UpdateProfile)
	tenantGroup.POST("/organization/support-access", middleware.RequireRole(orgAdmin), supportAccessHandler.Grant)
	tenantGroup.GET("/organization/support-access", middleware.RequireRole(orgAdmin), supportAccessHandler.Status)
	tenantGroup.POST("/organization/support-access/revoke", middleware.RequireRole(orgAdmin), supportAccessHandler.Revoke)
	tenantGroup.GET("/users", middleware.RequireRole(orgAdmin, pm), userHandler.List)
	tenantGroup.GET("/users/:id", middleware.RequireRole(orgAdmin, pm), userHandler.Get)
	tenantGroup.POST("/users", middleware.RequireRole(orgAdmin), userHandler.Create)
	tenantGroup.PATCH("/users/:id", middleware.RequireRole(orgAdmin), userHandler.Update)
	tenantGroup.POST("/users/:id/password", middleware.RequireRole(orgAdmin), passwords.ResetUser)

	// projects: everyone can read what they may see; the service decides who can change what
	tenantGroup.GET("/projects", projectHandler.List)
	tenantGroup.POST("/projects", middleware.RequireRole(orgAdmin, pm), projectHandler.Create)
	tenantGroup.GET("/projects/:id", projectHandler.Get)
	tenantGroup.PATCH("/projects/:id", projectHandler.Update)
	tenantGroup.DELETE("/projects/:id", projectHandler.Delete)
	tenantGroup.GET("/projects/:id/members", projectHandler.ListMembers)
	tenantGroup.POST("/projects/:id/members", projectHandler.AddMember)
	tenantGroup.DELETE("/projects/:id/members/:user_id", projectHandler.RemoveMember)
	tenantGroup.GET("/projects/:id/tasks", projectHandler.ListTasks)
	tenantGroup.POST("/projects/:id/tasks", projectHandler.CreateTask)

	// tasks
	tenantGroup.GET("/tasks", taskHandler.List)
	tenantGroup.GET("/tasks/:id", taskHandler.Get)
	tenantGroup.PATCH("/tasks/:id", taskHandler.Update)
	tenantGroup.DELETE("/tasks/:id", taskHandler.Delete)
	tenantGroup.GET("/my/tasks", taskHandler.ListMine)

	// comments (the service checks that the caller may see the task)
	tenantGroup.GET("/tasks/:id/comments", commentHandler.List)
	tenantGroup.POST("/tasks/:id/comments", commentHandler.Create)
	tenantGroup.DELETE("/comments/:id", commentHandler.Delete)

	// attachments (the service checks that the caller may see the task)
	tenantGroup.GET("/tasks/:id/attachments", attachmentHandler.List)
	tenantGroup.POST("/tasks/:id/attachments", attachmentHandler.Upload)
	tenantGroup.GET("/attachments/:id/download", attachmentHandler.Download)
	tenantGroup.DELETE("/attachments/:id", attachmentHandler.Delete)

	// dashboard: numbers only over what the caller may see
	tenantGroup.GET("/dashboard", dashboardHandler.Tenant)

	// notifications: always the caller's own
	tenantGroup.GET("/notifications", notificationHandler.List)
	tenantGroup.GET("/notifications/unread-count", notificationHandler.UnreadCount)
	tenantGroup.POST("/notifications/read-all", notificationHandler.MarkAllRead)
	tenantGroup.PATCH("/notifications/:id/read", notificationHandler.MarkRead)

	// audit log: Org Admin only
	tenantGroup.GET("/audit-logs", middleware.RequireRole(orgAdmin), auditHandler.List)

	return router
}
