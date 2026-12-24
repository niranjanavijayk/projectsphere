// TEST: checks file name and type helpers

package service

import (
	"strings"
	"testing"
)

func TestCleanFilename(t *testing.T) {
	cases := []struct{ in, want string }{
		{"report.pdf", "report.pdf"},
		{"../../evil.txt", "evil.txt"},
		{`C:\Users\me\notes.txt`, "notes.txt"},
		{"folder/sub/file.png", "file.png"},
		{"  spaced name.txt  ", "spaced name.txt"},
		{"bad\x00name\x07.txt", "badname.txt"},
		{"", ""},
		{"..", ".."}, // not a folder trick any more: it has no allowed extension and is rejected later
		{"/", ""},
		{".", ""},
	}
	for _, tc := range cases {
		if got := cleanFilename(tc.in); got != tc.want {
			t.Errorf("cleanFilename(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	long := cleanFilename(strings.Repeat("a", 400) + ".txt")
	if n := len([]rune(long)); n != 255 {
		t.Errorf("long name length = %d, want 255", n)
	}
}

func TestAllowedExtensions(t *testing.T) {
	for _, ext := range []string{".pdf", ".png", ".docx", ".zip", ".txt"} {
		if !allowedExtensions[ext] {
			t.Errorf("%s should be allowed", ext)
		}
	}
	for _, ext := range []string{".exe", ".html", ".svg", ".js", ".bat", ".php", ""} {
		if allowedExtensions[ext] {
			t.Errorf("%q must NOT be allowed", ext)
		}
	}
}

func TestNewStoredNameIsRandomAndKeepsExtension(t *testing.T) {
	a, err := newStoredName(".pdf")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := newStoredName(".pdf")
	if a == b {
		t.Error("two stored names must differ")
	}
	if !strings.HasSuffix(a, ".pdf") || len(a) != 32+len(".pdf") {
		t.Errorf("unexpected stored name %q", a)
	}
}
