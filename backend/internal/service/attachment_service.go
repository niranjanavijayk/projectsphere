package service // Part of the "service" package

// Imports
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

	// Imports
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

// Data shape: attachment service
type AttachmentService struct {
	attachments *repository.AttachmentRepository
	tasks       *TaskService
	notify      *NotificationService
	audit       *AuditService
	dir         string
	maxBytes    int64
}

// Create a new attachment service
func NewAttachmentService(attachments *repository.AttachmentRepository, tasks *TaskService, notify *NotificationService, audit *AuditService, dir string, maxBytes int64) *AttachmentService {
	// Check the condition
	if maxBytes <= 0 {
		// Keep a value in max bytes
		maxBytes = DefaultMaxUploadBytes
	}

	// Return the result
	return &AttachmentService{attachments: attachments, tasks: tasks, notify: notify, audit: audit, dir: dir, maxBytes: maxBytes}
}

// cleanFilename keeps only the file name: no folders, no control characters.
// "../../evil.txt" becomes "evil.txt". An empty result means "unusable".
func cleanFilename(name string) string {
	// Name comes from replace all
	name = strings.ReplaceAll(name, "\\", "/")

	// Name comes from base
	name = path.Base(name)

	// Name comes from map
	name = strings.Map(func(r rune) rune {
		// Check the condition
		if r < 32 || r == 127 {
			// Return the result
			return -1
		}
		return r // Return the result
	}, name)

	// Name comes from trim space
	name = strings.TrimSpace(name)

	// Check the condition
	if name == "" || name == "." || name == "/" {
		// Return the result
		return ""
	}

	// Check the condition
	if r := []rune(name); len(r) > 255 {
		// Name comes from string
		name = string(r[:255])
	}
	return name // Return the result
}

// New stored name
func newStoredName(ext string) (string, error) {
	// B comes from make
	b := make([]byte, 16)

	// Check the condition
	if _, err := rand.Read(b); err != nil {
		// Return the result
		return "", err
	}

	// Return the result
	return hex.EncodeToString(b) + ext, nil
}

// SERVICE: Get a page of records
func (s *AttachmentService) List(ctx context.Context, a Actor, taskID int, o ListOptions) ([]*ent.Attachment, int, error) {
	// Load it only if this user may see it
	if _, _, err := s.tasks.loadTask(ctx, a, taskID); err != nil {
		// Return the error to the caller
		return nil, 0, err
	}

	// Call list by task and get results
	items, total, err := s.attachments.ListByTask(ctx, a.TenantID, taskID, o)

	// Return the result
	return items, total, translate(err)
}

// Upload stores the file on disk under a random name and its details in the database.
// Anyone who may see the task may attach a file (a Team Member uploads deliverables).
// Upload: access, type, size, save file, save details
func (s *AttachmentService) Upload(ctx context.Context, a Actor, taskID int, filename string, content io.Reader) (*ent.Attachment, error) {
	// Load it only if this user may see it
	t, p, err := s.tasks.loadTask(ctx, a, taskID)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Original comes from clean filename
	original := cleanFilename(filename)

	// Check the condition
	if original == "" {
		// Stop with a "invalid" error
		return nil, invalid("file name is missing")
	}

	// Ext comes from to lower
	ext := strings.ToLower(filepath.Ext(original))

	// Check the condition
	if !allowedExtensions[ext] {
		// Stop with a "invalid" error
		return nil, invalid("this file type is not allowed")
	}

	// Look at the first bytes to find the REAL type, never trust what the client says.
	// Detect the real file type from its first bytes
	head := make([]byte, 512)

	// Call read full, get n
	n, err := io.ReadFull(content, head)

	// Stop if something failed
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		// Stop with a "invalid" error
		return nil, invalid("could not read the file")
	}

	// Keep a value in head
	head = head[:n]

	// Check the condition
	if n == 0 {
		// Stop with a "invalid" error
		return nil, invalid("the file is empty")
	}

	// Content type comes from detect content type
	contentType := http.DetectContentType(head)

	// Check the condition
	if strings.HasPrefix(contentType, "text/html") {
		// Stop with a "invalid" error
		return nil, invalid("html files are not allowed")
	}

	// Run it and check for an error
	if err := os.MkdirAll(s.dir, 0o750); err != nil {
		// Return the result
		return nil, fmt.Errorf("create upload folder: %w", err)
	}

	// Call new stored name, get stored
	stored, err := newStoredName(ext)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Full path comes from join
	fullPath := filepath.Join(s.dir, stored)

	// Call open file, get f
	f, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)

	// Stop if something failed
	if err != nil {
		// Return the result
		return nil, fmt.Errorf("create file: %w", err)
	}
	// read at most maxBytes+1 so we can tell "exactly at the limit" from "too big"
	written, copyErr := io.Copy(f, io.LimitReader(io.MultiReader(bytes.NewReader(head), content), s.maxBytes+1))

	// Close err comes from close
	closeErr := f.Close()

	// Check the condition
	if copyErr != nil || closeErr != nil {
		//   comes from remove
		_ = os.Remove(fullPath)

		// Return the result
		return nil, fmt.Errorf("write file: %w", errors.Join(copyErr, closeErr))
	}

	// Check the condition
	if written > s.maxBytes {
		//   comes from remove
		_ = os.Remove(fullPath)

		// Return the result
		return nil, tooLarge(fmt.Sprintf("file is too large (maximum %d MB)", s.maxBytes>>20))
	}

	// Call create, get att
	att, err := s.attachments.Create(ctx, a.TenantID, repository.AttachmentInput{
		TaskID:       t.ID,        // Fill in task ID
		UploadedByID: a.UserID,    // Fill in uploaded by ID
		OriginalName: original,    // Fill in original name
		StoredName:   stored,      // Fill in stored name
		ContentType:  contentType, // Fill in content type
		SizeBytes:    written,     // Fill in size bytes
	})

	// Stop if something failed
	if err != nil {
		//   comes from remove
		_ = os.Remove(fullPath) // do not leave an orphan file behind
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// Write an audit log line
	s.audit.Record(ctx, a, "attachment.uploaded", "attachment", att.ID, map[string]any{"task_id": t.ID, "name": original, "size_bytes": written})

	// Keep a value in recipients
	recipients := []int{p.ManagerID, t.CreatorID}

	// Was assignee ID sent?
	if t.AssigneeID != nil {
		// Recipients comes from append
		recipients = append(recipients, *t.AssigneeID)
	}

	// Keep a value in who
	who := "Someone"

	// Check the condition
	if att.Edges.UploadedBy != nil {
		// Keep a value in who
		who = att.Edges.UploadedBy.Name
	}
	// Send an in-app notification
	s.notify.NotifyMany(ctx, a, recipients, "attachment_added",
		fmt.Sprintf("%s uploaded \"%s\" to task \"%s\"", who, original, t.Title), "task", t.ID)

	// Return the result
	return att, nil
}

// Open returns the file details and an open file. The caller must close the file.
func (s *AttachmentService) Open(ctx context.Context, a Actor, id int) (*ent.Attachment, *os.File, error) {
	// Call get in tenant, get att
	att, err := s.attachments.GetInTenant(ctx, a.TenantID, id)

	// Stop if something failed
	if err != nil {
		// Return the result
		return nil, nil, translate(err)
	}
	// Load it only if this user may see it
	if _, _, err := s.tasks.loadTask(ctx, a, att.TaskID); err != nil {
		// Return the result
		return nil, nil, notFound("attachment not found")
	}
	// stored_name was generated by us (random hex), so this path cannot escape the upload folder
	f, err := os.Open(filepath.Join(s.dir, att.StoredName))

	// Stop if something failed
	if err != nil {
		// Check the condition
		if errors.Is(err, os.ErrNotExist) {
			// Return the result
			return nil, nil, notFound("file not found")
		}

		// Return the result
		return nil, nil, err
	}

	// Return the result
	return att, f, nil
}

// Delete: the uploader, the project manager or an Org Admin may delete a file.
func (s *AttachmentService) Delete(ctx context.Context, a Actor, id int) error {
	// Call get in tenant, get att
	att, err := s.attachments.GetInTenant(ctx, a.TenantID, id)

	// Stop if something failed
	if err != nil {
		// Return the result
		return translate(err)
	}
	// Load it only if this user may see it
	_, p, err := s.tasks.loadTask(ctx, a, att.TaskID)

	// Stop if something failed
	if err != nil {
		// Stop with a "not found" error
		return notFound("attachment not found")
	}

	// Check the condition
	if att.UploadedByID != a.UserID && !canManage(a, p) {
		// Stop with a "forbidden" error
		return forbidden("only the uploader, the project manager or an organization admin can delete this file")
	}

	// Call delete, get n
	n, err := s.attachments.Delete(ctx, a.TenantID, id)

	// Stop if something failed
	if err != nil {
		// Return the result
		return translate(err)
	}

	// Check the condition
	if n == 0 {
		// Stop with a "not found" error
		return notFound("attachment not found")
	}

	// Run it and check for an error
	if err := os.Remove(filepath.Join(s.dir, att.StoredName)); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Error("could not remove stored file", "error", err, "attachment_id", id)
	}
	// Write an audit log line
	s.audit.Record(ctx, a, "attachment.deleted", "attachment", id, map[string]any{"task_id": att.TaskID, "name": att.OriginalName})
	return nil // Finished with no error
}
