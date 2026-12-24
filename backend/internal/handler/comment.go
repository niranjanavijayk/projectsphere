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

// Data shape: comment handler
type CommentHandler struct {
	comments *service.CommentService
}

// Create a new comment handler
func NewCommentHandler(comments *service.CommentService) *CommentHandler {
	// Return the result
	return &CommentHandler{comments: comments}
}

// HANDLER: Get a page of records
func (h *CommentHandler) List(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Read the ID from the URL
	taskID, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read page, search and sort
	p := parseList(c)

	// Call list and get results
	items, total, err := h.comments.List(c.Request.Context(), a, taskID, p.options())

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, dto.NewPage(mapList(items, toCommentResponse), p.Page, p.PageSize, total))
}

// HANDLER: Add a new record
func (h *CommentHandler) Create(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Read the ID from the URL
	taskID, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Empty struct to hold the request body
	var req dto.CreateCommentRequest
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply 400 bad request
		badRequest(c, "invalid request")

		// Stop here
		return
	}

	// Call create, get created
	created, err := h.comments.Create(c.Request.Context(), a, taskID, req)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 201: created, send the new record
	c.JSON(http.StatusCreated, toCommentResponse(created))
}

// HANDLER: Remove a record
func (h *CommentHandler) Delete(c *gin.Context) {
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
	if err := h.comments.Delete(c.Request.Context(), a, id); err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 204: done, nothing to send
	c.Status(http.StatusNoContent)
}
