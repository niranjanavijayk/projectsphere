// TEST: checks paging and id input

package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func ginContext(target string) *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, target, nil)
	return c
}

func TestParseList_Defaults(t *testing.T) {
	p := parseList(ginContext("/x"))
	if p.Page != 1 || p.PageSize != 20 || p.Q != "" || p.Desc {
		t.Fatalf("unexpected defaults: %+v", p)
	}
}

func TestParseList_ClampsBadValues(t *testing.T) {
	p := parseList(ginContext("/x?page=-4&page_size=9999&order=DESC&q=%20hello%20"))
	if p.Page != 1 {
		t.Errorf("page = %d, want 1", p.Page)
	}
	if p.PageSize != 100 {
		t.Errorf("page_size = %d, want 100 (max)", p.PageSize)
	}
	if !p.Desc {
		t.Error("expected Desc=true")
	}
	if p.Q != "hello" {
		t.Errorf("q = %q, want trimmed hello", p.Q)
	}
}

func TestParseList_OffsetMath(t *testing.T) {
	o := parseList(ginContext("/x?page=3&page_size=10")).options()
	if o.Offset != 20 || o.Limit != 10 {
		t.Fatalf("offset/limit = %d/%d, want 20/10", o.Offset, o.Limit)
	}
}

func TestPathID_RejectsBadIDs(t *testing.T) {
	for _, bad := range []string{"abc", "0", "-1"} {
		c := ginContext("/x")
		c.Params = gin.Params{{Key: "id", Value: bad}}
		if _, ok := pathID(c, "id"); ok {
			t.Errorf("pathID accepted %q", bad)
		}
	}
	c := ginContext("/x")
	c.Params = gin.Params{{Key: "id", Value: "7"}}
	if id, ok := pathID(c, "id"); !ok || id != 7 {
		t.Errorf("pathID(7) = %d, %v", id, ok)
	}
}
