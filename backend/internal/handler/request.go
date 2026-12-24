package handler // Part of the "handler" package

// Imports
import (
	"strconv"
	"strings"

	// Imports
	"github.com/gin-gonic/gin"

	// Imports
	"projectsphere/internal/middleware"
	"projectsphere/internal/service"
)

// Data shape: list params
type listParams struct {
	Page     int // Field: page
	PageSize int // Field: page size
	Q        string
	Sort     string // Field: sort
	Desc     bool   // Field: desc
}

// parseList reads ?page=&page_size=&q=&sort=&order= with safe defaults and limits.
// Paging, search and sort values from the URL
func parseList(c *gin.Context) listParams {
	// Call atoi, get page
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))

	// Stop if something failed
	if err != nil || page < 1 {
		// Keep a value in page
		page = 1
	}

	// Call atoi, get size
	size, err := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	// Stop if something failed
	if err != nil || size < 1 {
		// Keep a value in size
		size = 20
	}

	// Check the condition
	if size > 100 {
		// Keep a value in size
		size = 100
	}

	// Q comes from trim space
	q := strings.TrimSpace(c.Query("q"))

	// Check the condition
	if len(q) > 100 {
		// Keep a value in q
		q = q[:100]
	}

	// Return the result
	return listParams{
		Page:     page, // Fill in page
		PageSize: size, // Fill in page size
		Q:        q,
		Sort:     c.Query("sort"),                             // Fill in sort
		Desc:     strings.EqualFold(c.Query("order"), "desc"), // Fill in desc
	}
}

// Options
func (p listParams) options() service.ListOptions {
	// Return the result
	return service.ListOptions{
		Q:      p.Q,
		Sort:   p.Sort,                    // Fill in sort
		Desc:   p.Desc,                    // Fill in desc
		Limit:  p.PageSize,                // Fill in limit
		Offset: (p.Page - 1) * p.PageSize, // Fill in offset
	}
}

// pathID reads a positive integer from the URL. On failure it already wrote the 400.
func pathID(c *gin.Context, name string) (int, bool) {
	// Call atoi, get id
	id, err := strconv.Atoi(c.Param(name))

	// Stop if something failed
	if err != nil || id < 1 {
		// Reply 400 bad request
		badRequest(c, "invalid "+name)

		// Return the result
		return 0, false
	}

	// Return the result
	return id, true
}

// optionalIntQuery reads ?name=123. ok=false means it was present but invalid (400 written).
func optionalIntQuery(c *gin.Context, name string) (value *int, ok bool) {
	// Raw comes from query
	raw := c.Query(name)

	// Check the condition
	if raw == "" {
		// Return the result
		return nil, true
	}

	// Call atoi, get n
	n, err := strconv.Atoi(raw)

	// Stop if something failed
	if err != nil || n < 1 {
		// Reply 400 bad request
		badRequest(c, "invalid "+name)

		// Return the result
		return nil, false
	}

	// Return the result
	return &n, true
}

// actorFrom builds the Actor from the verified JWT. The tenant comes ONLY from here.
// TENANT ISOLATION: organization id comes only from the token
func actorFrom(c *gin.Context) (service.Actor, bool) {
	claims, ok := middleware.Claims(c)

	// Stop if not valid
	if !ok || claims.TenantID == nil {
		c.AbortWithStatusJSON(403, gin.H{"code": "FORBIDDEN", "message": "tenant account required"})

		// Return the result
		return service.Actor{}, false
	}

	// Return the result
	return service.Actor{UserID: claims.UserID, Role: claims.Role, TenantID: *claims.TenantID}, true
}

// Task filter from
func taskFilterFrom(c *gin.Context) (service.TaskListFilter, bool) {
	f := service.TaskListFilter{ // Build f
		Status:   c.Query("status"),            // Fill in status
		Priority: c.Query("priority"),          // Fill in priority
		Overdue:  c.Query("overdue") == "true", // Fill in overdue
	}
	var ok bool

	// Check the condition
	if f.ProjectID, ok = optionalIntQuery(c, "project_id"); !ok {
		// Return the result
		return f, false
	}

	// Check the condition
	if f.AssigneeID, ok = optionalIntQuery(c, "assignee_id"); !ok {
		// Return the result
		return f, false
	}

	// Return the result
	return f, true
}
