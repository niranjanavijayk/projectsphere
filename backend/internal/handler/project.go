package handler // Part of the "handler" package

// Imports
import (
	"net/http"

	// Imports
	"github.com/gin-gonic/gin"

	// Imports
	"projectsphere/internal/dto"
	"projectsphere/internal/service"
)

// Data shape: project handler
type ProjectHandler struct {
	projects *service.ProjectService
	tasks    *service.TaskService
}

// Create a new project handler
func NewProjectHandler(projects *service.ProjectService, tasks *service.TaskService) *ProjectHandler {
	// Return the result
	return &ProjectHandler{projects: projects, tasks: tasks}
}

// HANDLER: Add a new record
func (h *ProjectHandler) Create(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Empty struct to hold the request body
	var req dto.CreateProjectRequest
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply 400 bad request
		badRequest(c, "invalid request")

		// Stop here
		return
	}

	// Call create, get p
	p, err := h.projects.Create(c.Request.Context(), a, req)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 201: created, send the new record
	c.JSON(http.StatusCreated, toProjectResponse(p))
}

// HANDLER: Get a page of records
func (h *ProjectHandler) List(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read page, search and sort
	p := parseList(c)

	// Call list and get results
	items, total, err := h.projects.List(c.Request.Context(), a, c.Query("status"), p.options())

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, dto.NewPage(mapList(items, toProjectResponse), p.Page, p.PageSize, total))
}

// HANDLER: Get one record
func (h *ProjectHandler) Get(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read the id from the URL
	id, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Call get, get p
	p, err := h.projects.Get(c.Request.Context(), a, id)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, toProjectResponse(p))
}

// HANDLER: Change a record
func (h *ProjectHandler) Update(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read the id from the URL
	id, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Empty struct to hold the request body
	var req dto.UpdateProjectRequest
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply 400 bad request
		badRequest(c, "invalid request")

		// Stop here
		return
	}

	// Call update, get p
	p, err := h.projects.Update(c.Request.Context(), a, id, req)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, toProjectResponse(p))
}

// HANDLER: Remove a record
func (h *ProjectHandler) Delete(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read the id from the URL
	id, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Run it and check for an error
	if err := h.projects.Delete(c.Request.Context(), a, id); err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 204: done, nothing to send
	c.Status(http.StatusNoContent)
}

// HANDLER: People on a project
func (h *ProjectHandler) ListMembers(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read the id from the URL
	id, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Call list members, get items
	items, err := h.projects.ListMembers(c.Request.Context(), a, id)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, gin.H{"data": mapList(items, toMemberResponse)})
}

// HANDLER: Add a person to a project
func (h *ProjectHandler) AddMember(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read the id from the URL
	id, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Empty struct to hold the request body
	var req dto.AddMemberRequest
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply 400 bad request
		badRequest(c, "invalid request")

		// Stop here
		return
	}

	// Run it and check for an error
	if err := h.projects.AddMember(c.Request.Context(), a, id, req.UserID); err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 204: done, nothing to send
	c.Status(http.StatusNoContent)
}

// HANDLER: Remove a person from a project
func (h *ProjectHandler) RemoveMember(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read the id from the URL
	id, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Read the ID from the URL
	userID, ok := pathID(c, "user_id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Run it and check for an error
	if err := h.projects.RemoveMember(c.Request.Context(), a, id, userID); err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 204: done, nothing to send
	c.Status(http.StatusNoContent)
}

// Create task
func (h *ProjectHandler) CreateTask(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read the id from the URL
	id, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Empty struct to hold the request body
	var req dto.CreateTaskRequest
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply 400 bad request
		badRequest(c, "invalid request")

		// Stop here
		return
	}

	// Call create, get t
	t, err := h.tasks.Create(c.Request.Context(), a, id, req)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 201: created, send the new record
	c.JSON(http.StatusCreated, toTaskResponse(t))
}

// List tasks
func (h *ProjectHandler) ListTasks(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read the id from the URL
	id, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	f, ok := taskFilterFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read page, search and sort
	p := parseList(c)

	// Call list by project and get results
	items, total, err := h.tasks.ListByProject(c.Request.Context(), a, id, f, p.options())

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, dto.NewPage(mapList(items, toTaskResponse), p.Page, p.PageSize, total))
}
