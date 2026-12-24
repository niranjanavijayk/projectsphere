package handler // Part of the "handler" package

// Imports
import (
	"net/http"

	// Imports
	"github.com/gin-gonic/gin"

	// Imports
	"projectsphere/ent"
	"projectsphere/internal/dto"
	"projectsphere/internal/service"
)

// Data shape: task handler
type TaskHandler struct {
	tasks *service.TaskService
}

// Create a new task handler
func NewTaskHandler(tasks *service.TaskService) *TaskHandler {
	// Return the result
	return &TaskHandler{tasks: tasks}
}

// HANDLER: Get a page of records
func (h *TaskHandler) List(c *gin.Context) {
	h.list(c, false)
}

// ListMine is "My Tasks".
func (h *TaskHandler) ListMine(c *gin.Context) {
	h.list(c, true)
}

// List
func (h *TaskHandler) list(c *gin.Context, mine bool) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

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
	var (
		items []*ent.Task
		total int
		err   error
	)

	// Check the condition
	if mine {
		// Call list mine and get results
		items, total, err = h.tasks.ListMine(c.Request.Context(), a, f, p.options())
	} else {
		// Call list and get results
		items, total, err = h.tasks.List(c.Request.Context(), a, f, p.options())
	}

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

// HANDLER: Get one record
func (h *TaskHandler) Get(c *gin.Context) {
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

	// Call get, get t
	t, err := h.tasks.Get(c.Request.Context(), a, id)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, toTaskResponse(t))
}

// PATCH /tasks/:id
func (h *TaskHandler) Update(c *gin.Context) {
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
	var req dto.UpdateTaskRequest
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply 400 bad request
		badRequest(c, "invalid request")

		// Stop here
		return
	}

	// Call update, get t
	t, err := h.tasks.Update(c.Request.Context(), a, id, req)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, toTaskResponse(t))
}

// HANDLER: Remove a record
func (h *TaskHandler) Delete(c *gin.Context) {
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
	if err := h.tasks.Delete(c.Request.Context(), a, id); err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 204: done, nothing to send
	c.Status(http.StatusNoContent)
}
