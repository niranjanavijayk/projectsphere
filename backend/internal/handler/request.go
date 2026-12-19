package handler

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"projectsphere/internal/middleware"
	"projectsphere/internal/service"
)

type listParams struct {
	Page     int
	PageSize int
	Q        string
	Sort     string
	Desc     bool
}

// parseList reads ?page=&page_size=&q=&sort=&order= with safe defaults and limits.
func parseList(c *gin.Context) listParams {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	size, err := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if err != nil || size < 1 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	q := strings.TrimSpace(c.Query("q"))
	if len(q) > 100 {
		q = q[:100]
	}
	return listParams{
		Page:     page,
		PageSize: size,
		Q:        q,
		Sort:     c.Query("sort"),
		Desc:     strings.EqualFold(c.Query("order"), "desc"),
	}
}

func (p listParams) options() service.ListOptions {
	return service.ListOptions{
		Q:      p.Q,
		Sort:   p.Sort,
		Desc:   p.Desc,
		Limit:  p.PageSize,
		Offset: (p.Page - 1) * p.PageSize,
	}
}

// pathID reads a positive integer from the URL. On failure it already wrote the 400.
func pathID(c *gin.Context, name string) (int, bool) {
	id, err := strconv.Atoi(c.Param(name))
	if err != nil || id < 1 {
		badRequest(c, "invalid "+name)
		return 0, false
	}
	return id, true
}

// optionalIntQuery reads ?name=123. ok=false means it was present but invalid (400 written).
func optionalIntQuery(c *gin.Context, name string) (value *int, ok bool) {
	raw := c.Query(name)
	if raw == "" {
		return nil, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		badRequest(c, "invalid "+name)
		return nil, false
	}
	return &n, true
}

// actorFrom builds the Actor from the verified JWT. The tenant comes ONLY from here.
func actorFrom(c *gin.Context) (service.Actor, bool) {
	claims, ok := middleware.Claims(c)
	if !ok || claims.TenantID == nil {
		c.AbortWithStatusJSON(403, gin.H{"code": "FORBIDDEN", "message": "tenant account required"})
		return service.Actor{}, false
	}
	return service.Actor{UserID: claims.UserID, Role: claims.Role, TenantID: *claims.TenantID}, true
}

func taskFilterFrom(c *gin.Context) (service.TaskListFilter, bool) {
	f := service.TaskListFilter{
		Status:   c.Query("status"),
		Priority: c.Query("priority"),
		Overdue:  c.Query("overdue") == "true",
	}
	var ok bool
	if f.ProjectID, ok = optionalIntQuery(c, "project_id"); !ok {
		return f, false
	}
	if f.AssigneeID, ok = optionalIntQuery(c, "assignee_id"); !ok {
		return f, false
	}
	return f, true
}
