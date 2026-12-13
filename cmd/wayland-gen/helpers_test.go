package main

import (
	"path/filepath"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("repo root: %v", err)
	}
	return root
}

func waylandRoot(t *testing.T) string {
	return filepath.Join(repoRoot(t), "wayland-protocols")
}

func loadCorpusT(t *testing.T) (*corpus, []parsedSource) {
	t.Helper()
	root := waylandRoot(t)
	files, err := discoverXML(root)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	parsed, err := parseAll(files)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	c := buildCorpus(parsed)
	return c, parsed
}

func renderT(t *testing.T, c *corpus) []renderedFile {
	t.Helper()
	files, err := renderCorpus(c)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return files
}

func findOutput(t *testing.T, files []renderedFile, rel string) []byte {
	t.Helper()
	for _, f := range files {
		if f.Rel == rel {
			return f.Data
		}
	}
	t.Fatalf("output %s not found", rel)
	return nil
}
