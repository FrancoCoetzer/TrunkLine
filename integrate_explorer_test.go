package main

import (
	"strings"
	"testing"
)

func TestExplorerMenu(t *testing.T) {
	keys := explorerMenu(`C:\Program Files\TrunkLine\trunkline.exe`)
	byPath := map[string]explorerKey{}
	for _, k := range keys {
		byPath[k.Path] = k
	}
	for _, root := range explorerRoots() {
		k, ok := byPath[root]
		if !ok || k.Values["WrittenBy"] != writtenBy || k.Values["SubCommands"] != "" || k.Values["MUIVerb"] != "TrunkLine" {
			t.Errorf("%s: %+v", root, k)
		}
		if _, ok := k.Values["SubCommands"]; !ok {
			t.Errorf("%s: no SubCommands value (an empty one makes it a submenu)", root)
		}
	}
	// A file's menu: the working copy items for files, in menuActions' order.
	var items []string
	for _, k := range keys {
		if rest, ok := strings.CutPrefix(k.Path, `*\shell\TrunkLine\shell\`); ok && !strings.Contains(rest, `\`) {
			items = append(items, k.Values["MUIVerb"])
		}
	}
	want := "Commit…|Show log|Diff|Blame|Add|Revert…|Lock…|Release lock|Open in TrunkLine"
	if got := strings.Join(items, "|"); got != want {
		t.Errorf("file menu: %s, want %s", got, want)
	}
	cmd := byPath[`*\shell\TrunkLine\shell\01-commit\command`].Values[""]
	if cmd != `"C:\Program Files\TrunkLine\trunkline.exe" commit -- "%1"` {
		t.Errorf("commit runs %s", cmd)
	}
	// Inside an open folder the path is %V; Update is there, Diff isn't.
	bg := byPath[`Directory\Background\shell\TrunkLine\shell\02-update\command`].Values[""]
	if !strings.HasSuffix(bg, `update -- "%V"`) {
		t.Errorf("background update runs %s", bg)
	}
	for p := range byPath {
		if strings.HasPrefix(p, `Directory\Background\`) && strings.Contains(p, "-diff") {
			t.Errorf("diff on a folder's background: %s", p)
		}
	}
	open := byPath[`*\shell\TrunkLine\shell\09-open`]
	if open.DWords["CommandFlags"] != explorerSeparatorBefore {
		t.Errorf("Open in TrunkLine has no line above it: %+v", open)
	}
}
