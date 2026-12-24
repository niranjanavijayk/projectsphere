// TEST: checks file upload and download

package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newUploadWorld is newWorld with a private upload folder and a tiny size limit (1 KB).
func newUploadWorld(t *testing.T) *world {
	t.Helper()
	w := newWorld(t)
	w.router = NewRouter(Deps{
		Logger:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		DB:             okPinger{},
		Client:         w.client,
		JWTSecret:      "test-secret-for-isolation-tests",
		UploadDir:      t.TempDir(),
		MaxUploadBytes: 1024,
	})
	return w
}

func decodeBody(rec *httptest.ResponseRecorder) map[string]any {
	var m map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &m)
	return m
}

func (w *world) raw(t *testing.T, token, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	w.router.ServeHTTP(rec, req)
	return rec
}

// upload sends a multipart form with one file field called "file".
func (w *world) upload(t *testing.T, token, path, filename string, content []byte) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	w.router.ServeHTTP(rec, req)
	return rec.Code, decodeBody(rec)
}

func TestAttachments_UploadListDownload(t *testing.T) {
	w := newUploadWorld(t)
	_, taskID, pmToken := w.createProjectWithTask(t)
	mToken := w.login(t, w.aMember)
	url := fmt.Sprintf("/tasks/%d/attachments", taskID)
	content := []byte("hello deliverable")

	code, body := w.upload(t, mToken, url, "notes.txt", content)
	expect(t, "member uploads", code, http.StatusCreated)
	attID := idOf(t, body)
	if body["original_name"] != "notes.txt" || int(body["size_bytes"].(float64)) != len(content) {
		t.Errorf("unexpected upload response: %v", body)
	}
	if body["uploaded_by_name"] != "a-member" {
		t.Errorf("uploaded_by_name = %v", body["uploaded_by_name"])
	}

	code, body = w.call(t, pmToken, http.MethodGet, url, nil)
	expect(t, "pm lists files", code, http.StatusOK)
	if totalOf(body) != 1 {
		t.Errorf("attachments total = %d, want 1", totalOf(body))
	}

	// the manager is told about the new file
	if got := w.unread(t, pmToken); got != 1 {
		t.Errorf("pm unread after upload = %d, want 1", got)
	}

	rec := w.raw(t, pmToken, http.MethodGet, fmt.Sprintf("/attachments/%d/download", attID))
	expect(t, "pm downloads", rec.Code, http.StatusOK)
	if !bytes.Equal(rec.Body.Bytes(), content) {
		t.Errorf("downloaded %q, want %q", rec.Body.String(), content)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment") || !strings.Contains(cd, "notes.txt") {
		t.Errorf("Content-Disposition = %q", cd)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("download must send X-Content-Type-Options: nosniff")
	}
}

func TestAttachments_UploadRules(t *testing.T) {
	w := newUploadWorld(t)
	_, taskID, _ := w.createProjectWithTask(t)
	mToken := w.login(t, w.aMember)
	url := fmt.Sprintf("/tasks/%d/attachments", taskID)

	code, _ := w.upload(t, mToken, url, "virus.exe", []byte("MZ-not-allowed"))
	expect(t, "exe file", code, http.StatusBadRequest)

	code, _ = w.upload(t, mToken, url, "page.html", []byte("<html><body>x</body></html>"))
	expect(t, "html extension", code, http.StatusBadRequest)

	code, _ = w.upload(t, mToken, url, "sneaky.txt", []byte("<html><body>x</body></html>"))
	expect(t, "html content in a txt file", code, http.StatusBadRequest)

	code, _ = w.upload(t, mToken, url, "empty.txt", nil)
	expect(t, "empty file", code, http.StatusBadRequest)

	code, _ = w.upload(t, mToken, url, "big.txt", bytes.Repeat([]byte("a"), 2000))
	expect(t, "file over the limit", code, http.StatusRequestEntityTooLarge)

	code, _ = w.call(t, mToken, http.MethodPost, url, map[string]any{"x": 1})
	expect(t, "no file field", code, http.StatusBadRequest)

	// a path in the file name is cut off
	code, body := w.upload(t, mToken, url, "../../evil.txt", []byte("ok"))
	expect(t, "traversal name", code, http.StatusCreated)
	if body["original_name"] != "evil.txt" {
		t.Errorf("original_name = %v, want evil.txt", body["original_name"])
	}
}

func TestAttachments_VisibilityIsolationAndDelete(t *testing.T) {
	w := newUploadWorld(t)
	_, taskID, pmToken := w.createProjectWithTask(t)
	mToken := w.login(t, w.aMember)
	url := fmt.Sprintf("/tasks/%d/attachments", taskID)

	code, body := w.upload(t, mToken, url, "a.txt", []byte("first"))
	expect(t, "member uploads", code, http.StatusCreated)
	firstID := idOf(t, body)
	downloadURL := fmt.Sprintf("/attachments/%d/download", firstID)
	deleteURL := fmt.Sprintf("/attachments/%d", firstID)

	// A colleague who cannot see the task: 404 for everything.
	oToken := w.login(t, w.aOtherMember)
	code, _ = w.call(t, oToken, http.MethodGet, url, nil)
	expect(t, "unassigned member lists", code, http.StatusNotFound)
	code, _ = w.upload(t, oToken, url, "b.txt", []byte("x"))
	expect(t, "unassigned member uploads", code, http.StatusNotFound)
	expect(t, "unassigned member downloads", w.raw(t, oToken, http.MethodGet, downloadURL).Code, http.StatusNotFound)
	expect(t, "unassigned member deletes", w.raw(t, oToken, http.MethodDelete, deleteURL).Code, http.StatusNotFound)

	// Another tenant: 404 for everything.
	bToken := w.login(t, w.bAdmin)
	code, _ = w.call(t, bToken, http.MethodGet, url, nil)
	expect(t, "tenant B lists", code, http.StatusNotFound)
	code, _ = w.upload(t, bToken, url, "b.txt", []byte("x"))
	expect(t, "tenant B uploads", code, http.StatusNotFound)
	expect(t, "tenant B downloads", w.raw(t, bToken, http.MethodGet, downloadURL).Code, http.StatusNotFound)
	expect(t, "tenant B deletes", w.raw(t, bToken, http.MethodDelete, deleteURL).Code, http.StatusNotFound)

	// The project manager can delete somebody else's file...
	expect(t, "pm deletes member file", w.raw(t, pmToken, http.MethodDelete, deleteURL).Code, http.StatusNoContent)
	expect(t, "download after delete", w.raw(t, pmToken, http.MethodGet, downloadURL).Code, http.StatusNotFound)

	// ...and an uploader can delete his own.
	code, body = w.upload(t, mToken, url, "c.txt", []byte("second"))
	expect(t, "member uploads again", code, http.StatusCreated)
	expect(t, "uploader deletes own", w.raw(t, mToken, http.MethodDelete, fmt.Sprintf("/attachments/%d", idOf(t, body))).Code, http.StatusNoContent)
}
