package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/internal/dto"
	"projectsphere/internal/service"
)

type NotificationHandler struct {
	notes *service.NotificationService
}

func NewNotificationHandler(notes *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notes: notes}
}

// List: GET /notifications?unread=true
func (h *NotificationHandler) List(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	p := parseList(c)
	items, total, err := h.notes.List(c.Request.Context(), a, c.Query("unread") == "true", p.options())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewPage(mapList(items, toNotificationResponse), p.Page, p.PageSize, total))
}

// UnreadCount: GET /notifications/unread-count (for the bell icon)
func (h *NotificationHandler) UnreadCount(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	n, err := h.notes.UnreadCount(c.Request.Context(), a)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"unread": n})
}

func (h *NotificationHandler) MarkRead(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	if err := h.notes.MarkRead(c.Request.Context(), a, id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	n, err := h.notes.MarkAllRead(c.Request.Context(), a)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": n})
}
