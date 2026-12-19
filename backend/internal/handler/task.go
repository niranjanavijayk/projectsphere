package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/ent"
	"projectsphere/internal/dto"
	"projectsphere/internal/service"
)

type TaskHandler struct {
	tasks *service.TaskService
}

func NewTaskHandler(tasks *service.TaskService) *TaskHandler {
	return &TaskHandler{tasks: tasks}
}

func (h *TaskHandler) List(c *gin.Context) {
	h.list(c, false)
}

// ListMine is "My Tasks".
func (h *TaskHandler) ListMine(c *gin.Context) {
	h.list(c, true)
}

func (h *TaskHandler) list(c *gin.Context, mine bool) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	f, ok := taskFilterFrom(c)
	if !ok {
		return
	}
	p := parseList(c)
	var (
		items []*ent.Task
		total int
		err   error
	)
	if mine {
		items, total, err = h.tasks.ListMine(c.Request.Context(), a, f, p.options())
	} else {
		items, total, err = h.tasks.List(c.Request.Context(), a, f, p.options())
	}
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewPage(mapList(items, toTaskResponse), p.Page, p.PageSize, total))
}

func (h *TaskHandler) Get(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	t, err := h.tasks.Get(c.Request.Context(), a, id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toTaskResponse(t))
}

func (h *TaskHandler) Update(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, "invalid request")
		return
	}
	t, err := h.tasks.Update(c.Request.Context(), a, id, req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toTaskResponse(t))
}

func (h *TaskHandler) Delete(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	if err := h.tasks.Delete(c.Request.Context(), a, id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
