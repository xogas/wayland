// Command wayland-gen generates Go bindings from Wayland protocol XML.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	root := flag.String("root", "wayland-protocols", "input directory containing protocol XML files")
	out := flag.String("out", ".", "output module root")
	flag.Parse()
	if err := generate(*root, *out); err != nil {
		fmt.Fprintln(os.Stderr, "wayland-gen:", err)
		os.Exit(1)
	}
}

// generate renders all outputs in memory before writing, so a parse, build, or
// render error leaves the tree untouched.
func generate(root, out string) error {
	files, err := discoverXML(root)
	if err != nil {
		return err
	}
	parsed, err := parseAll(files)
	if err != nil {
		return err
	}
	c := buildCorpus(parsed)
	outputs, err := renderCorpus(c)
	if err != nil {
		return err
	}
	return writeOutputs(out, outputs)
}
