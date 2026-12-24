// TEST: checks request ids

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID())
	r.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, GetRequestID(c)) })
	return r
}

func doRequest(r *gin.Engine, header string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	if header != "" {
		req.Header.Set(RequestIDHeader, header)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestRequestID_GeneratedWhenMissing(t *testing.T) {
	rec := doRequest(newTestRouter(), "")
	if rec.Header().Get(RequestIDHeader) == "" {
		t.Fatal("expected a generated request id header")
	}
	if rec.Body.String() != rec.Header().Get(RequestIDHeader) {
		t.Error("context id and header id should match")
	}
}

func TestRequestID_ReusesValidClientID(t *testing.T) {
	rec := doRequest(newTestRouter(), "abc-123_XYZ")
	if got := rec.Header().Get(RequestIDHeader); got != "abc-123_XYZ" {
		t.Errorf("expected client id to be reused, got %q", got)
	}
}

func TestRequestID_ReplacesUnsafeClientID(t *testing.T) {
	rec := doRequest(newTestRouter(), "bad id with spaces")
	if got := rec.Header().Get(RequestIDHeader); got == "bad id with spaces" || got == "" {
		t.Errorf("unsafe id should be replaced, got %q", got)
	}
}
