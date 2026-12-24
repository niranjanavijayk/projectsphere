package server // This file is in the "server" package

// Imports
import (
	"log/slog"
	"os"
	"path/filepath"

	// Imports
	"github.com/gin-gonic/gin"

	// Imports
	"projectsphere/ent"
	entuser "projectsphere/ent/user"
	"projectsphere/internal/handler"
	"projectsphere/internal/middleware"
	"projectsphere/internal/repository"
	"projectsphere/internal/service"
)

// Deps are the things the router needs from the outside world.
type Deps struct {
	Logger    *slog.Logger   // Writes logs
	DB        handler.Pinger // Used by the health check
	Client    *ent.Client    // Database client
	JWTSecret string         // Secret that signs tokens
	// UploadDir is where attachment files are stored. Empty = a folder inside the OS temp dir.
	UploadDir string // Field: upload dir
	// MaxUploadBytes limits ONE uploaded file. 0 = default (10 MB).
	MaxUploadBytes int64 // Field: max upload bytes
}

// NewRouter builds the Gin engine, global middleware and every route.
func NewRouter(d Deps) *gin.Engine {
	// Folder for uploaded files
	uploadDir := d.UploadDir

	// None given?
	if uploadDir == "" {
		// Use a temporary folder
		uploadDir = filepath.Join(os.TempDir(), "projectsphere_uploads")
	}

	// New empty Gin server
	router := gin.New()

	// Trust no forwarded IP (replaced later in this function)
	_ = router.SetTrustedProxies(nil) // do not trust X-Forwarded-For from anyone

	// Run these for the routes below
	router.Use(
		// Gives each request an ID
		middleware.RequestID(),

		// Logs each request
		middleware.AccessLog(d.Logger),

		// A crash returns 500 instead of stopping the server
		gin.Recovery(),
	)

	// Is the app and database alive?
	router.GET("/health", handler.NewHealthHandler(d.DB).Check)

	// FLOW: route -> middleware -> handler -> service -> repository
	// ---- repositories (data layer) ----
	userRepo := repository.NewUserRepository(d.Client)                 // Users table
	tenantRepo := repository.NewTenantRepository(d.Client)             // Organizations table
	projectRepo := repository.NewProjectRepository(d.Client)           // Projects table
	taskRepo := repository.NewTaskRepository(d.Client)                 // Tasks table
	commentRepo := repository.NewCommentRepository(d.Client)           // Comments table
	notificationRepo := repository.NewNotificationRepository(d.Client) // Notifications table
	auditRepo := repository.NewAuditRepository(d.Client)               // Audit log table
	attachmentRepo := repository.NewAttachmentRepository(d.Client)     // Attachments table

	// ---- services (business rules) ----
	auditService := service.NewAuditService(auditRepo)                      // Audit rules
	notificationService := service.NewNotificationService(notificationRepo) // Notification rules
	authService := service.NewAuthService(userRepo, d.JWTSecret)            // Login rules
	tenantService := service.NewTenantService(tenantRepo, auditService)     // Organization rules
	userService := service.NewUserService(userRepo, auditService)           // People rules

	// Password reset
	passwords := handler.NewPasswordHandler(service.NewPasswordService(userRepo, auditService))

	// Project rules
	projectService := service.NewProjectService(projectRepo, userRepo, notificationService, auditService)

	// Task rules
	taskService := service.NewTaskService(taskRepo, userRepo, projectService, notificationService, auditService)

	// Comment rules
	commentService := service.NewCommentService(commentRepo, taskService, notificationService, auditService)

	// File rules
	attachmentService := service.NewAttachmentService(attachmentRepo, taskService, notificationService, auditService, uploadDir, d.MaxUploadBytes)

	// Dashboard counts
	dashboardService := service.NewDashboardService(taskRepo, projectRepo, userRepo, tenantRepo, auditService)

	// Platform settings
	platformService := service.NewPlatformService(repository.NewPlatformRepository(d.Client), auditService)

	// Temporary support access
	supportAccessService := service.NewSupportAccessService(repository.NewSupportAccessRepository(d.Client), auditService)

	// ---- handlers (HTTP) ----
	platformHandler := handler.NewPlatformHandler(platformService)             // Settings requests
	authHandler := handler.NewAuthHandler(authService)                         // Login requests
	tenantHandler := handler.NewTenantHandler(tenantService)                   // Organization requests
	userHandler := handler.NewUserHandler(userService)                         // People requests
	projectHandler := handler.NewProjectHandler(projectService, taskService)   // Project requests
	taskHandler := handler.NewTaskHandler(taskService)                         // Task requests
	commentHandler := handler.NewCommentHandler(commentService)                // Comment requests
	notificationHandler := handler.NewNotificationHandler(notificationService) // Notification requests
	auditHandler := handler.NewAuditHandler(auditService)                      // Audit requests

	// File requests
	attachmentHandler := handler.NewAttachmentHandler(attachmentService, d.MaxUploadBytes)
	dashboardHandler := handler.NewDashboardHandler(dashboardService) // Dashboard requests

	// Support access requests
	supportAccessHandler := handler.NewSupportAccessHandler(supportAccessService)

	// Login check used by protected routes
	authMW := middleware.Auth(d.JWTSecret, d.Client)

	// Trust the nginx container for the real IP
	_ = router.SetTrustedProxies([]string{"172.16.0.0/12"}) // the nginx container

	// Safety headers
	router.Use(middleware.Security())

	// Swagger API pages
	registerDocs(router)

	// ---- public / any logged-in user ----
	authGroup := router.Group("/auth")
	// Sign in: rate limit first, then the login handler
	authGroup.POST("/login", middleware.LoginLimit(), authHandler.Login) // Sign in
	authGroup.GET("/me", authMW, authHandler.Me)                         // Who am I (token needed)
	authGroup.POST("/logout", authMW, func(c *gin.Context) {             // Sign out

		// 204: success; the browser discards the token
		c.Status(204)
	})

	// ---- Super Admin only (platform level, no tenant data) ----
	adminGroup := router.Group("/admin")
	// Only Super Admin can use /admin routes
	adminGroup.Use(authMW, middleware.RequireRole(entuser.RoleSuperAdmin))

	// Create an organization
	adminGroup.POST("/tenants", platformHandler.RegistrationOpen, tenantHandler.Create)
	adminGroup.GET("/settings", platformHandler.Get)                        // Read platform settings
	adminGroup.PUT("/settings", platformHandler.Update)                     // Save platform settings
	adminGroup.GET("/tenants", tenantHandler.List)                          // List organizations
	adminGroup.PATCH("/tenants/:id/status", tenantHandler.SetStatus)        // Activate or deactivate
	adminGroup.POST("/tenants/:id/admin-password", passwords.ResetOrgAdmin) // Reset an organization admin password
	adminGroup.GET("/activity", auditHandler.Platform)                      // Platform activity
	adminGroup.GET("/dashboard", dashboardHandler.Platform)                 // Platform numbers

	// Is support access on?
	adminGroup.GET("/tenants/:id/support-access", supportAccessHandler.AdminStatus)
	adminGroup.GET("/tenants/:id/support-view", supportAccessHandler.AdminView) // Read-only summary, if allowed

	// ---- tenant users only. The tenant id comes from the JWT, never from the request. ----
	orgAdmin := entuser.RoleOrgAdmin

	// Role name: Project Manager
	pm := entuser.RoleProjectManager

	// Role name: Team Member
	member := entuser.RoleTeamMember

	// Organization routes
	tenantGroup := router.Group("")
	// Organization users only
	tenantGroup.Use(authMW, middleware.RequireRole(orgAdmin, pm, member))

	// users: Org Admin manages, Project Manager can look people up (to assign work)
	tenantGroup.GET("/organization", tenantHandler.Profile) // View organization

	// Edit organization
	tenantGroup.PATCH("/organization", middleware.RequireRole(orgAdmin), tenantHandler.UpdateProfile)

	// Allow support access
	tenantGroup.POST("/organization/support-access", middleware.RequireRole(orgAdmin), supportAccessHandler.Grant)

	// See support access status
	tenantGroup.GET("/organization/support-access", middleware.RequireRole(orgAdmin), supportAccessHandler.Status)

	// Cancel support access
	tenantGroup.POST("/organization/support-access/revoke", middleware.RequireRole(orgAdmin), supportAccessHandler.Revoke)
	// People: list and manage
	tenantGroup.GET("/users", middleware.RequireRole(orgAdmin, pm), userHandler.List)

	// One person
	tenantGroup.GET("/users/:id", middleware.RequireRole(orgAdmin, pm), userHandler.Get)

	// Add a person
	tenantGroup.POST("/users", middleware.RequireRole(orgAdmin), userHandler.Create)

	// Change a person
	tenantGroup.PATCH("/users/:id", middleware.RequireRole(orgAdmin), userHandler.Update)

	// Reset a password
	tenantGroup.POST("/users/:id/password", middleware.RequireRole(orgAdmin), passwords.ResetUser)

	// projects: everyone can read what they may see; the service decides who can change what
	tenantGroup.GET("/projects", projectHandler.List) // List projects

	// Create a project
	tenantGroup.POST("/projects", middleware.RequireRole(orgAdmin, pm), projectHandler.Create)
	tenantGroup.GET("/projects/:id", projectHandler.Get)                 // One project
	tenantGroup.PATCH("/projects/:id", projectHandler.Update)            // Edit a project
	tenantGroup.DELETE("/projects/:id", projectHandler.Delete)           // Delete a project
	tenantGroup.GET("/projects/:id/members", projectHandler.ListMembers) // List members
	tenantGroup.POST("/projects/:id/members", projectHandler.AddMember)  // Add a member

	// Remove a member
	tenantGroup.DELETE("/projects/:id/members/:user_id", projectHandler.RemoveMember)
	tenantGroup.GET("/projects/:id/tasks", projectHandler.ListTasks)   // Tasks of a project
	tenantGroup.POST("/projects/:id/tasks", projectHandler.CreateTask) // Create a task

	// tasks
	tenantGroup.GET("/tasks", taskHandler.List)    // All visible tasks
	tenantGroup.GET("/tasks/:id", taskHandler.Get) // One task
	// Update a task (status, title and so on)
	tenantGroup.PATCH("/tasks/:id", taskHandler.Update)  // Change a task
	tenantGroup.DELETE("/tasks/:id", taskHandler.Delete) // Delete a task
	tenantGroup.GET("/my/tasks", taskHandler.ListMine)   // My tasks

	// comments (the service checks that the caller may see the task)
	tenantGroup.GET("/tasks/:id/comments", commentHandler.List)    // List comments
	tenantGroup.POST("/tasks/:id/comments", commentHandler.Create) // Add a comment
	tenantGroup.DELETE("/comments/:id", commentHandler.Delete)     // Delete a comment

	// attachments (the service checks that the caller may see the task)
	tenantGroup.GET("/tasks/:id/attachments", attachmentHandler.List) // List files
	// Upload a file to a task
	tenantGroup.POST("/tasks/:id/attachments", attachmentHandler.Upload)     // Upload a file
	tenantGroup.GET("/attachments/:id/download", attachmentHandler.Download) // Download a file
	tenantGroup.DELETE("/attachments/:id", attachmentHandler.Delete)         // Delete a file

	// dashboard: numbers only over what the caller may see
	tenantGroup.GET("/dashboard", dashboardHandler.Tenant) // Dashboard numbers

	// notifications: always the caller's own
	tenantGroup.GET("/notifications", notificationHandler.List) // My notifications

	// Unread count
	tenantGroup.GET("/notifications/unread-count", notificationHandler.UnreadCount)

	// Mark all read
	tenantGroup.POST("/notifications/read-all", notificationHandler.MarkAllRead)
	tenantGroup.PATCH("/notifications/:id/read", notificationHandler.MarkRead) // Mark one read

	// audit log: Org Admin only
	tenantGroup.GET("/audit-logs", middleware.RequireRole(orgAdmin), auditHandler.List)

	return router // Give the finished server back
}
