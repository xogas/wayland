package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

var hostPathRE = regexp.MustCompile(`(^|[^A-Za-z0-9_])(/home/|/Users/|[A-Za-z]:\\)`)
var timestampRE = regexp.MustCompile(`\b20[0-9]{2}-[0-9]{2}-[0-9]{2}\b`)

func TestGeneratedNoHostPaths(t *testing.T) {
	c, _ := loadCorpusT(t)
	outputs := renderT(t, c)
	root := repoRoot(t)
	for _, o := range outputs {
		s := string(o.Data)
		if !strings.HasPrefix(s, generatedHeader) {
			t.Fatalf("%s: missing generated header", o.Rel)
		}
		if strings.Contains(s, root) {
			t.Fatalf("%s: contains host checkout path", o.Rel)
		}
		if strings.Contains(s, "wayland-protocols/") {
			t.Fatalf("%s: contains input path", o.Rel)
		}
		if hostPathRE.MatchString(s) {
			t.Fatalf("%s: contains host absolute path", o.Rel)
		}
		if timestampRE.MatchString(s) {
			t.Fatalf("%s: contains a timestamp", o.Rel)
		}
	}
}

func TestGeneratedDeterministicRender(t *testing.T) {
	root := waylandRoot(t)
	files, err := discoverXML(root)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	parsed, err := parseAll(files)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	c1 := buildCorpus(parsed)
	c2 := buildCorpus(parsed)
	out1 := renderT(t, c1)
	out2 := renderT(t, c2)
	if len(out1) != len(out2) {
		t.Fatalf("render counts differ: %d vs %d", len(out1), len(out2))
	}
	for n := range out1 {
		if out1[n].Rel != out2[n].Rel {
			t.Fatalf("render order differs at %d: %s vs %s", n, out1[n].Rel, out2[n].Rel)
		}
		if !bytes.Equal(out1[n].Data, out2[n].Data) {
			t.Fatalf("%s: render is not deterministic", out1[n].Rel)
		}
	}
}
