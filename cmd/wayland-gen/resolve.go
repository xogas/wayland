package main

import (
	"sort"
	"strings"
)

func resolveDuplicates(c *corpus) {
	names := make([]string, 0, len(c.byName))
	for name := range c.byName {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		defs := c.byName[name]
		for _, d := range defs {
			d.Winner = d
		}
		if len(defs) == 1 {
			continue
		}
		var stable []*iface
		for _, d := range defs {
			if d.Protocol.Tier == "stable" {
				stable = append(stable, d)
			}
		}
		winner := stable[0]
		for _, d := range defs {
			d.Winner = winner
			if d != winner {
				d.IsLoser = true
			}
		}
	}
}

func resolvePackage(c *corpus, pk *pkg) {
	for _, i := range pk.Interfaces {
		for _, m := range i.Requests {
			for _, a := range m.Args {
				resolveArg(c, i, m, a)
			}
		}
		for _, m := range i.Events {
			for _, a := range m.Args {
				resolveArg(c, i, m, a)
			}
		}
	}
}

func resolveArg(c *corpus, i *iface, m *msg, a *arg) {
	if a.InterfaceName != "" {
		a.Target = resolveInterface(c, i, a.InterfaceName)
	} else if a.Type == "new_id" && i.Name == "wl_registry" && m.Name == "bind" && i.Pkg.ImportPath == "" {
		a.Dynamic = true
	}
	if a.EnumName != "" {
		enumIface := i
		enumName := a.EnumName
		if dot := strings.LastIndex(enumName, "."); dot >= 0 {
			enumIface = resolveInterface(c, i, enumName[:dot])
			enumName = enumName[dot+1:]
		}
		a.EnumTarget = enumIface
		a.Enum = findEnum(enumIface, enumName)
	}
}

func resolveInterface(c *corpus, src *iface, name string) *iface {
	if local, ok := src.Pkg.byName[name]; ok {
		return local
	}
	return c.byName[name][0].Winner
}

func findEnum(i *iface, name string) *enum {
	for _, en := range i.Enums {
		if en.Name == name {
			return en
		}
	}
	return nil
}
