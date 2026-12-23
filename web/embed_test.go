package web

import (
	"io/fs"
	"strings"
	"testing"
)

// Back must load the page again: htmx's own Back handling can leave controls dead.
func TestBackReloadsPage(t *testing.T) {
	b, err := fs.ReadFile(Templates, "layout.html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	cfg, script := strings.Index(page, `"history": "reload"`), strings.Index(page, `static "htmx.min.js"`)
	if cfg < 0 {
		t.Error(`htmx-config has no "history": "reload"`)
	}
	if cfg > script {
		t.Error("htmx-config must come before the htmx script")
	}
}
