package main

// The Windows Explorer menu: a TrunkLine submenu in the classic right-click
// menu (on Windows 11 under "Show more options"), made of registry keys under
// HKCU\Software\Classes, so no DLL and no administrator rights. The items
// are menuActions; each runs `trunkline <action> -- <path>`.
//
// A classic menu can't look at what was clicked (that needs a shell
// extension DLL), so it shows the working copy items everywhere; outside a
// working copy, Open in TrunkLine offers a checkout or an import.

import (
	"fmt"
	"runtime"
	"slices"
)

// explorerKey is one key of the menu, relative to the classes key, with its
// string values ("" is the key's default value) and DWORD values.
type explorerKey struct {
	Path   string
	Values map[string]string
	DWords map[string]uint32
}

// explorerTargets are where the menu appears: on a file, on a folder, and
// on the background of an open folder (%V is that folder).
var explorerTargets = []struct{ class, on, arg string }{
	{`*`, "file", "%1"},
	{`Directory`, "folder", "%1"},
	{`Directory\Background`, "background", "%V"},
}

// useExplorer: integrate writes the Explorer menu (Windows), not the Linux
// file managers' (the tests of those turn it off; integrate_test.go).
var useExplorer = runtime.GOOS == "windows"

// explorerSeparatorBefore is ECF_SEPARATORBEFORE: a line above the item.
const explorerSeparatorBefore = 0x20

// explorerMenu is every key of the menu, run by exe. The submenu's own key
// has the writtenBy value: integrate only replaces or removes a key with it.
func explorerMenu(exe string) []explorerKey {
	quoted := `"` + exe + `"`
	var keys []explorerKey
	for _, t := range explorerTargets {
		base := t.class + `\shell\TrunkLine`
		keys = append(keys, explorerKey{Path: base, Values: map[string]string{
			"MUIVerb":     "TrunkLine",
			"Icon":        quoted + ",0",
			"SubCommands": "", // empty: the items are in the shell subkey below
			"WrittenBy":   writtenBy,
		}})
		n := 0
		for _, a := range menuActions {
			if !a.WC || !slices.Contains(a.On, t.on) {
				continue
			}
			n++
			// Explorer sorts the items by key name: a number keeps menuActions' order.
			item := fmt.Sprintf(`%s\shell\%02d-%s`, base, n, a.Action)
			k := explorerKey{Path: item, Values: map[string]string{"MUIVerb": a.Label}}
			if a.Action == "open" {
				k.DWords = map[string]uint32{"CommandFlags": explorerSeparatorBefore}
			}
			keys = append(keys, k, explorerKey{Path: item + `\command`, Values: map[string]string{
				"": fmt.Sprintf(`%s %s -- "%s"`, quoted, a.Action, t.arg),
			}})
		}
	}
	return keys
}

// explorerRoots are the submenus' own keys, the ones integrate removes.
func explorerRoots() []string {
	var r []string
	for _, t := range explorerTargets {
		r = append(r, t.class+`\shell\TrunkLine`)
	}
	return r
}
