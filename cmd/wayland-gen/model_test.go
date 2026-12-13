package main

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
)

func TestGeneratorMetadata(t *testing.T) {
	c, parsed := loadCorpusT(t)
	if len(c.protocols) != len(parsed) {
		t.Fatalf("protocols = %d, want %d input files", len(c.protocols), len(parsed))
	}
	wantInterfaces := 0
	for _, ps := range parsed {
		wantInterfaces += len(ps.XML.Interfaces)
	}
	if len(c.interfaces) != wantInterfaces {
		t.Fatalf("interfaces = %d, want %d from input", len(c.interfaces), wantInterfaces)
	}

	for _, ps := range parsed {
		proto := findProtocol(t, c, ps.Source.Rel)
		if proto.Name != ps.XML.Name {
			t.Fatalf("%s: protocol name = %q, want %q", ps.Source.Rel, proto.Name, ps.XML.Name)
		}
		if len(proto.Interfaces) != len(ps.XML.Interfaces) {
			t.Fatalf("%s: interfaces = %d, want %d", ps.Source.Rel, len(proto.Interfaces), len(ps.XML.Interfaces))
		}
		for n, xi := range ps.XML.Interfaces {
			i := proto.Interfaces[n]
			version, err := strconv.ParseUint(xi.Version, 0, 32)
			if err != nil {
				t.Fatalf("%s: version: %v", ps.Source.Rel, err)
			}
			if i.Name != xi.Name || i.Version != uint32(version) {
				t.Fatalf("%s: interface %d = %s v%d, want %s v%d", ps.Source.Rel, n, i.Name, i.Version, xi.Name, version)
			}
			wantFrozen := xi.Frozen == "true"
			if i.Frozen != wantFrozen {
				t.Fatalf("%s: %s frozen = %v, want %v", ps.Source.Rel, i.Name, i.Frozen, wantFrozen)
			}
			compareMessages(t, ps.Source.Rel, i, i.Requests, xi.Requests, true)
			compareMessages(t, ps.Source.Rel, i, i.Events, xi.Events, false)
			compareEnums(t, ps.Source.Rel, i, xi)
		}
	}

	metaVars := metaVariableNames(c)
	outputs := renderT(t, c)
	meta := findOutput(t, outputs, "interfaces_gen.go")
	for _, i := range c.interfaces {
		varName := metaVars[i]
		if strings.Count(string(meta), "var "+varName+" = &Interface{") != 1 {
			t.Fatalf("%s: metadata variable %s missing or repeated", i.Name, varName)
		}
		if !bytes.Contains(meta, []byte("\t"+varName+",\n")) {
			t.Fatalf("%s: %s missing from allInterfaces", i.Name, varName)
		}
	}
	for name, defs := range c.byName {
		winner := defs[0].Winner
		if winner.Protocol.Tier != "" && winner.Protocol.Tier != "stable" && len(defs) > 1 {
			t.Fatalf("%s: winner is not stable", name)
		}
		prefix := strconv.Quote(name) + ":"
		if !metaLineMatches(meta, prefix, metaVars[winner]+",") {
			t.Fatalf("%s: generatedInterfaces entry missing", name)
		}
		for _, d := range defs {
			if d != winner && !d.IsLoser {
				t.Fatalf("%s: duplicate %s is not marked loser", name, d.Protocol.XML)
			}
		}
	}
	// Every interface metadata variable name is unique.
	seen := map[string]bool{}
	for i, name := range metaVars {
		if seen[name] {
			t.Fatalf("metadata variable %s reused by %s", name, i.Name)
		}
		seen[name] = true
	}
}

func findProtocol(t *testing.T, c *corpus, rel string) *protocol {
	t.Helper()
	for _, p := range c.protocols {
		if p.Rel == rel {
			return p
		}
	}
	t.Fatalf("protocol %s not found", rel)
	return nil
}

func compareMessages(t *testing.T, rel string, i *iface, got []*msg, want []xmlMessage, _ bool) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %s messages = %d, want %d", rel, i.Name, len(got), len(want))
	}
	for n, xm := range want {
		m := got[n]
		if m.Name != xm.Name {
			t.Fatalf("%s: %s message %d = %s, want %s", rel, i.Name, n, m.Name, xm.Name)
		}
		wantSince := uint32(1)
		if xm.Since != "" {
			v, err := strconv.ParseUint(xm.Since, 0, 32)
			if err != nil {
				t.Fatalf("%s: %s.%s since: %v", rel, i.Name, xm.Name, err)
			}
			wantSince = uint32(v)
		}
		if m.Since != wantSince {
			t.Fatalf("%s: %s.%s since = %d, want %d", rel, i.Name, m.Name, m.Since, wantSince)
		}
		wantDep := uint32(0)
		if xm.DeprecatedSince != "" {
			v, err := strconv.ParseUint(xm.DeprecatedSince, 0, 32)
			if err != nil {
				t.Fatalf("%s: %s.%s deprecated: %v", rel, i.Name, xm.Name, err)
			}
			wantDep = uint32(v)
		}
		if m.DeprecatedSince != wantDep {
			t.Fatalf("%s: %s.%s deprecatedSince = %d, want %d", rel, i.Name, m.Name, m.DeprecatedSince, wantDep)
		}
		if m.Destructor != (xm.Type == "destructor") {
			t.Fatalf("%s: %s.%s destructor mismatch", rel, i.Name, m.Name)
		}
		if int(m.Opcode) != n {
			t.Fatalf("%s: %s.%s opcode = %d, want %d", rel, i.Name, m.Name, m.Opcode, n)
		}
		if len(m.Args) != len(xm.Args) {
			t.Fatalf("%s: %s.%s args = %d, want %d", rel, i.Name, m.Name, len(m.Args), len(xm.Args))
		}
		for an, xa := range xm.Args {
			a := m.Args[an]
			if a.Name != xa.Name || a.Type != xa.Type {
				t.Fatalf("%s: %s.%s arg %d = %s/%s, want %s/%s", rel, i.Name, m.Name, an, a.Name, a.Type, xa.Name, xa.Type)
			}
			if a.InterfaceName != xa.Interface {
				t.Fatalf("%s: %s.%s.%s interface = %q, want %q", rel, i.Name, m.Name, a.Name, a.InterfaceName, xa.Interface)
			}
			if a.EnumName != xa.Enum {
				t.Fatalf("%s: %s.%s.%s enum = %q, want %q", rel, i.Name, m.Name, a.Name, a.EnumName, xa.Enum)
			}
			wantAllow := xa.AllowNull == "true" || xa.AllowNull == "1"
			if a.AllowNull != wantAllow {
				t.Fatalf("%s: %s.%s.%s allowNull = %v, want %v", rel, i.Name, m.Name, a.Name, a.AllowNull, wantAllow)
			}
			if (xa.Type == "object" || xa.Type == "new_id") && xa.Interface != "" {
				if a.Target == nil || a.Target.Name != xa.Interface {
					t.Fatalf("%s: %s.%s.%s unresolved target %q", rel, i.Name, m.Name, a.Name, xa.Interface)
				}
			}
			if xa.Enum != "" {
				if a.Enum == nil {
					t.Fatalf("%s: %s.%s.%s unresolved enum %q", rel, i.Name, m.Name, a.Name, xa.Enum)
				}
				wantEnum := xa.Enum
				if dot := strings.LastIndex(wantEnum, "."); dot >= 0 {
					wantEnum = wantEnum[dot+1:]
				}
				if a.Enum.Name != wantEnum {
					t.Fatalf("%s: %s.%s.%s enum = %s, want %s", rel, i.Name, m.Name, a.Name, a.Enum.Name, wantEnum)
				}
			}
		}
	}
}

func compareEnums(t *testing.T, rel string, i *iface, xi xmlInterface) {
	t.Helper()
	if len(i.Enums) != len(xi.Enums) {
		t.Fatalf("%s: %s enums = %d, want %d", rel, i.Name, len(i.Enums), len(xi.Enums))
	}
	for n, xe := range xi.Enums {
		en := i.Enums[n]
		if en.Name != xe.Name {
			t.Fatalf("%s: %s enum %d = %s, want %s", rel, i.Name, n, en.Name, xe.Name)
		}
		wantSince := uint32(1)
		if xe.Since != "" {
			v, err := strconv.ParseUint(xe.Since, 0, 32)
			if err != nil {
				t.Fatalf("%s: %s.%s since: %v", rel, i.Name, xe.Name, err)
			}
			wantSince = uint32(v)
		}
		if en.Since != wantSince {
			t.Fatalf("%s: %s.%s since = %d, want %d", rel, i.Name, en.Name, en.Since, wantSince)
		}
		if en.Bitfield != (xe.Bitfield == "true") {
			t.Fatalf("%s: %s.%s bitfield mismatch", rel, i.Name, en.Name)
		}
		if len(en.Entries) != len(xe.Entries) {
			t.Fatalf("%s: %s.%s entries = %d, want %d", rel, i.Name, en.Name, len(en.Entries), len(xe.Entries))
		}
		for m, xentry := range xe.Entries {
			e := en.Entries[m]
			wantValue, err := strconv.ParseInt(xentry.Value, 0, 64)
			if err != nil {
				t.Fatalf("%s: %s.%s.%s value: %v", rel, i.Name, en.Name, xentry.Name, err)
			}
			if e.Name != xentry.Name || e.Value != wantValue {
				t.Fatalf("%s: %s.%s entry %d = %s=%d, want %s=%d", rel, i.Name, en.Name, m, e.Name, e.Value, xentry.Name, wantValue)
			}
			wantEntrySince := uint32(1)
			if xentry.Since != "" {
				v, err := strconv.ParseUint(xentry.Since, 0, 32)
				if err != nil {
					t.Fatalf("%s: %s.%s.%s since: %v", rel, i.Name, en.Name, xentry.Name, err)
				}
				wantEntrySince = uint32(v)
			}
			if e.Since != wantEntrySince {
				t.Fatalf("%s: %s.%s.%s since = %d, want %d", rel, i.Name, en.Name, e.Name, e.Since, wantEntrySince)
			}
			wantDep := uint32(0)
			if xentry.DeprecatedSince != "" {
				v, err := strconv.ParseUint(xentry.DeprecatedSince, 0, 32)
				if err != nil {
					t.Fatalf("%s: %s.%s.%s deprecated: %v", rel, i.Name, en.Name, xentry.Name, err)
				}
				wantDep = uint32(v)
			}
			if e.DeprecatedSince != wantDep {
				t.Fatalf("%s: %s.%s.%s deprecatedSince = %d, want %d", rel, i.Name, en.Name, e.Name, e.DeprecatedSince, wantDep)
			}
		}
	}
}

func TestRegistryBindWireArgs(t *testing.T) {
	c, _ := loadCorpusT(t)
	registry := c.root.byName["wl_registry"]
	if registry == nil {
		t.Fatal("wl_registry missing")
	}
	var bind *msg
	for _, m := range registry.Requests {
		if m.Name == "bind" {
			bind = m
		}
	}
	if bind == nil {
		t.Fatal("wl_registry.bind missing")
	}
	if len(bind.Args) != 2 || bind.Args[0].Name != "name" || bind.Args[1].Name != "id" {
		t.Fatalf("wl_registry.bind args = %+v, want name/id only", bind.Args)
	}
	if !bind.Args[1].Dynamic {
		t.Fatal("wl_registry.bind new_id is not dynamic")
	}
}

func metaLineMatches(data []byte, prefix, suffix string) bool {
	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, prefix) && strings.HasSuffix(line, suffix) {
			return true
		}
	}
	return false
}
