package handler // Part of the "handler" package

// Imports
import (
	"errors"
	"mime"
	"net/http"
	"strings"

	// Imports
	"github.com/gin-gonic/gin"

	// Imports
	"projectsphere/internal/dto"
	"projectsphere/internal/service"
)

// Data shape: attachment handler
type AttachmentHandler struct {
	attachments *service.AttachmentService
	maxBody     int64
}

// maxBytes is the limit of one file; the request body gets a little extra room
// for the multipart headers.
func NewAttachmentHandler(attachments *service.AttachmentService, maxBytes int64) *AttachmentHandler {
	// Check the condition
	if maxBytes <= 0 {
		// Keep a value in max bytes
		maxBytes = service.DefaultMaxUploadBytes
	}

	// Return the result
	return &AttachmentHandler{attachments: attachments, maxBody: maxBytes + 1<<20}
}

// HANDLER: Get a page of records
func (h *AttachmentHandler) List(c *gin.Context) {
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
	items, total, err := h.attachments.List(c.Request.Context(), a, taskID, p.options())

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, dto.NewPage(mapList(items, toAttachmentResponse), p.Page, p.PageSize, total))
}

// Upload: POST /tasks/:id/attachments, multipart form with ONE field called "file".
func (h *AttachmentHandler) Upload(c *gin.Context) {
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

	// Set body
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxBody)

	// Call form file, get header
	header, err := c.FormFile("file")

	// Stop if something failed
	if err != nil {
		var tooBig *http.MaxBytesError

		// Check the condition
		if errors.As(err, &tooBig) {
			// Reply request entity too large with JSON
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"code": "FILE_TOO_LARGE", "message": "file is too large"})

			// Stop here
			return
		}

		// Reply 400 bad request
		badRequest(c, "a file is required (form field name: file)")

		// Stop here
		return
	}

	// Call open, get file
	file, err := header.Open()

	// Stop if something failed
	if err != nil {
		// Reply 400 bad request
		badRequest(c, "could not read the file")

		// Stop here
		return
	}
	// Runs when this function ends
	defer file.Close()

	// Call upload, get att
	att, err := h.attachments.Upload(c.Request.Context(), a, taskID, header.Filename, file)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 201: created, send the new record
	c.JSON(http.StatusCreated, toAttachmentResponse(att))
}

// Download: GET /attachments/:id/download. Always sent as a download, never shown inside the page.
func (h *AttachmentHandler) Download(c *gin.Context) {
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

	// Call open and get results
	att, file, err := h.attachments.Open(c.Request.Context(), a, id)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// Runs when this function ends
	defer file.Close()

	// Keep a value in content type
	contentType := att.ContentType

	// Check the condition
	if strings.HasPrefix(contentType, "text/html") {
		// Keep a value in content type
		contentType = "application/octet-stream"
	}

	// Disposition comes from format media type
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": att.OriginalName})

	// Check the condition
	if disposition == "" {
		// Keep a value in disposition
		disposition = "attachment"
	}
	c.DataFromReader(http.StatusOK, att.SizeBytes, contentType, file, map[string]string{
		"Content-Disposition":    disposition,
		"X-Content-Type-Options": "nosniff",
	})
}

// HANDLER: Remove a record
func (h *AttachmentHandler) Delete(c *gin.Context) {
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
	if err := h.attachments.Delete(c.Request.Context(), a, id); err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 204: done, nothing to send
	c.Status(http.StatusNoContent)
}
