package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"projectsphere/ent"
	"projectsphere/internal/repository"
)

// DefaultMaxUploadBytes is the size limit of ONE uploaded file (10 MB).
const DefaultMaxUploadBytes int64 = 10 << 20

// Only these file types may be uploaded. An allow-list is safer than a block-list.
var allowedExtensions = map[string]bool{
	".pdf": true, ".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
	".txt": true, ".md": true, ".csv": true,
	".doc": true, ".docx": true, ".xls": true, ".xlsx": true, ".ppt": true, ".pptx": true,
	".zip": true,
}

type AttachmentService struct {
	attachments *repository.AttachmentRepository
	tasks       *TaskService
	notify      *NotificationService
	audit       *AuditService
	dir         string
	maxBytes    int64
}

func NewAttachmentService(attachments *repository.AttachmentRepository, tasks *TaskService, notify *NotificationService, audit *AuditService, dir string, maxBytes int64) *AttachmentService {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxUploadBytes
	}
	return &AttachmentService{attachments: attachments, tasks: tasks, notify: notify, audit: audit, dir: dir, maxBytes: maxBytes}
}

// cleanFilename keeps only the file name: no folders, no control characters.
// "../../evil.txt" becomes "evil.txt". An empty result means "unusable".
func cleanFilename(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = path.Base(name)
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == "/" {
		return ""
	}
	if r := []rune(name); len(r) > 255 {
		name = string(r[:255])
	}
	return name
}

func newStoredName(ext string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b) + ext, nil
}

func (s *AttachmentService) List(ctx context.Context, a Actor, taskID int, o ListOptions) ([]*ent.Attachment, int, error) {
	if _, _, err := s.tasks.loadTask(ctx, a, taskID); err != nil {
		return nil, 0, err
	}
	items, total, err := s.attachments.ListByTask(ctx, a.TenantID, taskID, o)
	return items, total, translate(err)
}

// Upload stores the file on disk under a random name and its details in the database.
// Anyone who may see the task may attach a file (a Team Member uploads deliverables).
func (s *AttachmentService) Upload(ctx context.Context, a Actor, taskID int, filename string, content io.Reader) (*ent.Attachment, error) {
	t, p, err := s.tasks.loadTask(ctx, a, taskID)
	if err != nil {
		return nil, err
	}
	original := cleanFilename(filename)
	if original == "" {
		return nil, invalid("file name is missing")
	}
	ext := strings.ToLower(filepath.Ext(original))
	if !allowedExtensions[ext] {
		return nil, invalid("this file type is not allowed")
	}

	// Look at the first bytes to find the REAL type, never trust what the client says.
	head := make([]byte, 512)
	n, err := io.ReadFull(content, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, invalid("could not read the file")
	}
	head = head[:n]
	if n == 0 {
		return nil, invalid("the file is empty")
	}
	contentType := http.DetectContentType(head)
	if strings.HasPrefix(contentType, "text/html") {
		return nil, invalid("html files are not allowed")
	}

	if err := os.MkdirAll(s.dir, 0o750); err != nil {
		return nil, fmt.Errorf("create upload folder: %w", err)
	}
	stored, err := newStoredName(ext)
	if err != nil {
		return nil, err
	}
	fullPath := filepath.Join(s.dir, stored)
	f, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return nil, fmt.Errorf("create file: %w", err)
	}
	// read at most maxBytes+1 so we can tell "exactly at the limit" from "too big"
	written, copyErr := io.Copy(f, io.LimitReader(io.MultiReader(bytes.NewReader(head), content), s.maxBytes+1))
	closeErr := f.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(fullPath)
		return nil, fmt.Errorf("write file: %w", errors.Join(copyErr, closeErr))
	}
	if written > s.maxBytes {
		_ = os.Remove(fullPath)
		return nil, tooLarge(fmt.Sprintf("file is too large (maximum %d MB)", s.maxBytes>>20))
	}

	att, err := s.attachments.Create(ctx, a.TenantID, repository.AttachmentInput{
		TaskID:       t.ID,
		UploadedByID: a.UserID,
		OriginalName: original,
		StoredName:   stored,
		ContentType:  contentType,
		SizeBytes:    written,
	})
	if err != nil {
		_ = os.Remove(fullPath) // do not leave an orphan file behind
		return nil, translate(err)
	}

	s.audit.Record(ctx, a, "attachment.uploaded", "attachment", att.ID, map[string]any{"task_id": t.ID, "name": original, "size_bytes": written})

	recipients := []int{p.ManagerID, t.CreatorID}
	if t.AssigneeID != nil {
		recipients = append(recipients, *t.AssigneeID)
	}
	who := "Someone"
	if att.Edges.UploadedBy != nil {
		who = att.Edges.UploadedBy.Name
	}
	s.notify.NotifyMany(ctx, a, recipients, "attachment_added",
		fmt.Sprintf("%s uploaded \"%s\" to task \"%s\"", who, original, t.Title), "task", t.ID)
	return att, nil
}

// Open returns the file details and an open file. The caller must close the file.
func (s *AttachmentService) Open(ctx context.Context, a Actor, id int) (*ent.Attachment, *os.File, error) {
	att, err := s.attachments.GetInTenant(ctx, a.TenantID, id)
	if err != nil {
		return nil, nil, translate(err)
	}
	if _, _, err := s.tasks.loadTask(ctx, a, att.TaskID); err != nil {
		return nil, nil, notFound("attachment not found")
	}
	// stored_name was generated by us (random hex), so this path cannot escape the upload folder
	f, err := os.Open(filepath.Join(s.dir, att.StoredName))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil, notFound("file not found")
		}
		return nil, nil, err
	}
	return att, f, nil
}

// Delete: the uploader, the project manager or an Org Admin may delete a file.
func (s *AttachmentService) Delete(ctx context.Context, a Actor, id int) error {
	att, err := s.attachments.GetInTenant(ctx, a.TenantID, id)
	if err != nil {
		return translate(err)
	}
	_, p, err := s.tasks.loadTask(ctx, a, att.TaskID)
	if err != nil {
		return notFound("attachment not found")
	}
	if att.UploadedByID != a.UserID && !canManage(a, p) {
		return forbidden("only the uploader, the project manager or an organization admin can delete this file")
	}
	n, err := s.attachments.Delete(ctx, a.TenantID, id)
	if err != nil {
		return translate(err)
	}
	if n == 0 {
		return notFound("attachment not found")
	}
	if err := os.Remove(filepath.Join(s.dir, att.StoredName)); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Error("could not remove stored file", "error", err, "attachment_id", id)
	}
	s.audit.Record(ctx, a, "attachment.deleted", "attachment", id, map[string]any{"task_id": att.TaskID, "name": att.OriginalName})
	return nil
}
