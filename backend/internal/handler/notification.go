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

// Data shape: notification handler
type NotificationHandler struct {
	notes *service.NotificationService
}

// Create a new notification handler
func NewNotificationHandler(notes *service.NotificationService) *NotificationHandler {
	// Return the result
	return &NotificationHandler{notes: notes}
}

// List: GET /notifications?unread=true
func (h *NotificationHandler) List(c *gin.Context) {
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
	items, total, err := h.notes.List(c.Request.Context(), a, c.Query("unread") == "true", p.options())

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, dto.NewPage(mapList(items, toNotificationResponse), p.Page, p.PageSize, total))
}

// UnreadCount: GET /notifications/unread-count (for the bell icon)
func (h *NotificationHandler) UnreadCount(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Call unread count, get n
	n, err := h.notes.UnreadCount(c.Request.Context(), a)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, gin.H{"unread": n})
}

// HANDLER: Mark one as read
func (h *NotificationHandler) MarkRead(c *gin.Context) {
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
	if err := h.notes.MarkRead(c.Request.Context(), a, id); err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 204: done, nothing to send
	c.Status(http.StatusNoContent)
}

// HANDLER: Mark all as read
func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Call mark all read, get n
	n, err := h.notes.MarkAllRead(c.Request.Context(), a)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, gin.H{"updated": n})
}
