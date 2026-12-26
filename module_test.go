package imaging

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestNoFileImportsOwnModule keeps the package usable as a drop-in replacement:
//
//	replace github.com/disintegration/imaging => github.com/nao1215/imaging vX.Y.Z
//
// "go mod tidy" also loads the test files of a module's direct imports. If one
// of them imported this package by its own path, the module would be used under
// two paths, which tidy rejects.
func TestNoFileImportsOwnModule(t *testing.T) {
	t.Parallel()

	const module = "github.com/nao1215/imaging"

	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no Go files found")
	}
	for _, name := range files {
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range f.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			if path == module || strings.HasPrefix(path, module+"/") {
				t.Errorf("%s imports %s: a replace of disintegration/imaging with this module would fail in go mod tidy", name, path)
			}
		}
	}
}
