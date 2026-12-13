package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

var hostPathRE = regexp.MustCompile(`(^|[^A-Za-z0-9_])(/home/|/Users/|[A-Za-z]:\\)`)
var timestampRE = regexp.MustCompile(`\b20[0-9]{2}-[0-9]{2}-[0-9]{2}\b`)

func TestRenderReproducible(t *testing.T) {
	c, parsed := loadCorpusT(t)
	out1 := renderT(t, c)
	out2 := renderT(t, buildCorpus(parsed))
	root := repoRoot(t)
	if len(out1) != len(out2) {
		t.Fatalf("render counts differ: %d vs %d", len(out1), len(out2))
	}
	for n := range out1 {
		if out1[n].Rel != out2[n].Rel {
			t.Fatalf("render order differs at %d: %s vs %s", n, out1[n].Rel, out2[n].Rel)
		}
		if !bytes.Equal(out1[n].Data, out2[n].Data) {
			t.Fatalf("%s: render is not reproducible", out1[n].Rel)
		}
		s := string(out1[n].Data)
		if !strings.HasPrefix(s, generatedHeader) {
			t.Fatalf("%s: missing generated header", out1[n].Rel)
		}
		if strings.Contains(s, root) {
			t.Fatalf("%s: contains host checkout path", out1[n].Rel)
		}
		if strings.Contains(s, "wayland-protocols/") {
			t.Fatalf("%s: contains input path", out1[n].Rel)
		}
		if hostPathRE.MatchString(s) {
			t.Fatalf("%s: contains host absolute path", out1[n].Rel)
		}
		if timestampRE.MatchString(s) {
			t.Fatalf("%s: contains a timestamp", out1[n].Rel)
		}
	}
}
