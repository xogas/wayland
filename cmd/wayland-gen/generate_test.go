package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const minimalCoreXML = `<?xml version="1.0" encoding="UTF-8"?>
<protocol name="wayland">
  <interface name="wl_display" version="1">
    <request name="sync">
      <arg name="callback" type="new_id" interface="wl_callback"/>
    </request>
    <request name="get_registry">
      <arg name="registry" type="new_id" interface="wl_registry"/>
    </request>
  </interface>
  <interface name="wl_registry" version="1">
    <request name="bind">
      <arg name="name" type="uint"/>
      <arg name="id" type="new_id"/>
    </request>
    <event name="global">
      <arg name="name" type="uint"/>
      <arg name="interface" type="string"/>
      <arg name="version" type="uint"/>
    </event>
    <event name="global_remove">
      <arg name="name" type="uint"/>
    </event>
  </interface>
  <interface name="wl_callback" version="1">
    <event name="done">
      <arg name="callback_data" type="uint"/>
    </event>
  </interface>
</protocol>`

func writeFileT(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func newValidRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFileT(t, filepath.Join(root, "wayland.xml"), minimalCoreXML)
	return root
}

func TestGeneratorImportAliasCollisions(t *testing.T) {
	root := newValidRoot(t)
	writeFileT(t, filepath.Join(root, "staging", "foo-bar", "foo-bar.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<protocol name="foo_bar_a">
  <interface name="alpha_one" version="1"><event name="done"/></interface>
</protocol>`)
	writeFileT(t, filepath.Join(root, "unstable", "foo_bar", "foo_bar.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<protocol name="foo_bar_b">
  <interface name="beta_two" version="1"><event name="done"/></interface>
</protocol>`)
	writeFileT(t, filepath.Join(root, "staging", "ref", "ref.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<protocol name="ref">
  <interface name="ref_manager" version="1">
    <request name="use">
      <arg name="a" type="object" interface="alpha_one"/>
      <arg name="b" type="object" interface="beta_two"/>
    </request>
  </interface>
</protocol>`)
	out := t.TempDir()
	if err := generate(options{Root: root, Out: out}); err != nil {
		t.Fatalf("generate: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(out, "protocols", "staging", "ref", "ref_gen.go"))
	if err != nil {
		t.Fatalf("read ref output: %v", err)
	}
	s := string(data)
	if !strings.Contains(s, `"github.com/xogas/wayland/protocols/staging/foo-bar"`) {
		t.Fatalf("missing first same-name package import:\n%s", s)
	}
	if !strings.Contains(s, `unstablefoobar "github.com/xogas/wayland/protocols/unstable/foo_bar"`) {
		t.Fatalf("missing disambiguated import alias:\n%s", s)
	}
	if !strings.Contains(s, "a *foobar.AlphaOne") || !strings.Contains(s, "b *unstablefoobar.BetaTwo") {
		t.Fatalf("cross-package parameter types are not disambiguated:\n%s", s)
	}
}
