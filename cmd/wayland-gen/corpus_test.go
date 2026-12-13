package main

import (
	"bytes"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneratedLayout(t *testing.T) {
	c, _ := loadCorpusT(t)
	outputs := renderT(t, c)
	root := repoRoot(t)

	wantFiles := 2 + len(c.pkgs) - 1
	if len(outputs) != wantFiles {
		t.Fatalf("outputs = %d, want %d", len(outputs), wantFiles)
	}
	findOutput(t, outputs, "wayland_gen.go")
	findOutput(t, outputs, "interfaces_gen.go")
	for _, o := range outputs {
		if !bytes.HasPrefix(o.Data, []byte(generatedHeader)) {
			t.Fatalf("%s: missing generated header", o.Rel)
		}
		formatted, err := format.Source(o.Data)
		if err != nil {
			t.Fatalf("%s: not valid Go: %v", o.Rel, err)
		}
		if !bytes.Equal(formatted, o.Data) {
			t.Fatalf("%s: not gofmt-clean", o.Rel)
		}
		wantPkg := "wayland"
		if strings.HasPrefix(o.Rel, "protocols/") {
			parts := strings.Split(o.Rel, "/")
			wantPkg = packageName(parts[2])
			wantFile := strings.ReplaceAll(parts[2], "-", "_") + "_gen.go"
			if parts[3] != wantFile {
				t.Fatalf("%s: file name = %s, want %s", o.Rel, parts[3], wantFile)
			}
		}
		f, err := parser.ParseFile(token.NewFileSet(), o.Rel, o.Data, parser.PackageClauseOnly)
		if err != nil {
			t.Fatalf("%s: parse package: %v", o.Rel, err)
		}
		if f.Name.Name != wantPkg {
			t.Fatalf("%s: package = %s, want %s", o.Rel, f.Name.Name, wantPkg)
		}
		onDisk, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(o.Rel)))
		if err != nil {
			t.Fatalf("%s: not generated on disk (run make generate): %v", o.Rel, err)
		}
		if !bytes.Equal(onDisk, o.Data) {
			t.Fatalf("%s: committed output is stale (run make generate)", o.Rel)
		}
	}
	// No extra or handwritten Go files under protocols/.
	want := map[string]bool{}
	for _, o := range outputs {
		want[o.Rel] = true
	}
	var found []string
	err := filepath.WalkDir(filepath.Join(root, "protocols"), func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if strings.HasSuffix(rel, ".go") {
			found = append(found, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk protocols: %v", err)
	}
	if len(found) != len(outputs)-2 {
		t.Fatalf("protocol .go files = %d, want %d", len(found), len(outputs)-2)
	}
	for _, rel := range found {
		if !want[rel] {
			t.Fatalf("unexpected generated file %s", rel)
		}
		if strings.HasSuffix(rel, "_test.go") {
			t.Fatalf("test file under protocols/: %s", rel)
		}
	}
}
