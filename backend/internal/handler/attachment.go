package handler

import (
	"errors"
	"mime"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"projectsphere/internal/dto"
	"projectsphere/internal/service"
)

type AttachmentHandler struct {
	attachments *service.AttachmentService
	maxBody     int64
}

// maxBytes is the limit of one file; the request body gets a little extra room
// for the multipart headers.
func NewAttachmentHandler(attachments *service.AttachmentService, maxBytes int64) *AttachmentHandler {
	if maxBytes <= 0 {
		maxBytes = service.DefaultMaxUploadBytes
	}
	return &AttachmentHandler{attachments: attachments, maxBody: maxBytes + 1<<20}
}

func (h *AttachmentHandler) List(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	taskID, ok := pathID(c, "id")
	if !ok {
		return
	}
	p := parseList(c)
	items, total, err := h.attachments.List(c.Request.Context(), a, taskID, p.options())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewPage(mapList(items, toAttachmentResponse), p.Page, p.PageSize, total))
}

// Upload: POST /tasks/:id/attachments, multipart form with ONE field called "file".
func (h *AttachmentHandler) Upload(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	taskID, ok := pathID(c, "id")
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxBody)
	header, err := c.FormFile("file")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"code": "FILE_TOO_LARGE", "message": "file is too large"})
			return
		}
		badRequest(c, "a file is required (form field name: file)")
		return
	}
	file, err := header.Open()
	if err != nil {
		badRequest(c, "could not read the file")
		return
	}
	defer file.Close()

	att, err := h.attachments.Upload(c.Request.Context(), a, taskID, header.Filename, file)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toAttachmentResponse(att))
}

// Download: GET /attachments/:id/download. Always sent as a download, never shown inside the page.
func (h *AttachmentHandler) Download(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	att, file, err := h.attachments.Open(c.Request.Context(), a, id)
	if err != nil {
		respondError(c, err)
		return
	}
	defer file.Close()

	contentType := att.ContentType
	if strings.HasPrefix(contentType, "text/html") {
		contentType = "application/octet-stream"
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": att.OriginalName})
	if disposition == "" {
		disposition = "attachment"
	}
	c.DataFromReader(http.StatusOK, att.SizeBytes, contentType, file, map[string]string{
		"Content-Disposition":    disposition,
		"X-Content-Type-Options": "nosniff",
	})
}

func (h *AttachmentHandler) Delete(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	if err := h.attachments.Delete(c.Request.Context(), a, id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
