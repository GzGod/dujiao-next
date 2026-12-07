//go:build fullstack

package web

import (
	"bytes"
	"io/fs"
	"testing"
)

func TestEmbeddedAdminUsesRuntimeBase(t *testing.T) {
	index, err := fs.ReadFile(AdminFS(), "index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(index, []byte(`<base href="`+adminBasePlaceholder+`/">`)) ||
		bytes.Contains(index, []byte(`src="/assets/`)) ||
		bytes.Contains(index, []byte(`href="/assets/`)) {
		t.Fatal("embedded admin assets require frontend/admin build:fullstack")
	}
}
