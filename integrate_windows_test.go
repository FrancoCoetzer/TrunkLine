//go:build windows

package main

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/sys/windows/registry"
)

// The menu written, replaced and removed for real, under a test key instead
// of HKCU\Software\Classes.
func TestIntegrateExplorerRegistry(t *testing.T) {
	const test = `Software\TrunkLineTest`
	savedC, savedS, savedU := explorerClasses, explorerSettings, useExplorer
	explorerClasses, explorerSettings, useExplorer = test+`\Classes`, test+`\Settings`, true
	t.Cleanup(func() {
		explorerClasses, explorerSettings, useExplorer = savedC, savedS, savedU
		_ = deleteKeyTree(registry.CURRENT_USER, test)
	})
	exists := func(path string) bool {
		k, err := registry.OpenKey(registry.CURRENT_USER, explorerClasses+`\`+path, registry.QUERY_VALUE)
		if err == nil {
			k.Close()
		}
		return err == nil
	}
	run := func(want int, args ...string) string {
		t.Helper()
		var out strings.Builder
		if code := runIntegrate(args, &out); code != want {
			t.Fatalf("integrate %v: exit %d: %s", args, code, out.String())
		}
		return out.String()
	}
	menu := `*\shell\TrunkLine\shell\01-commit\command`

	run(0)
	if !exists(menu) || !exists(`Directory\Background\shell\TrunkLine`) {
		t.Fatal("integrate wrote no menu")
	}
	k, _ := registry.OpenKey(registry.CURRENT_USER, explorerClasses+`\`+menu, registry.QUERY_VALUE)
	cmd, _, _ := k.GetStringValue("")
	k.Close()
	if !strings.Contains(cmd, `commit -- "%1"`) {
		t.Errorf("commit runs %s", cmd)
	}
	run(0) // again: replaces its own

	// Removed by the user: an install or update leaves it out.
	if out := run(0, "--remove"); !strings.Contains(out, "removed") || exists(menu) {
		t.Fatalf("remove: %s", out)
	}
	if out := run(0, "--remove"); !strings.Contains(out, "No TrunkLine menus") {
		t.Errorf("second remove: %s", out)
	}
	if run(0, "--setup"); exists(menu) {
		t.Error("the setup put back a menu the user removed")
	}
	// Added again by hand: the setup keeps it, and uninstalling removes it.
	run(0)
	run(0, "--setup")
	if !exists(menu) {
		t.Fatal("no menu after integrate and --setup")
	}
	run(0, "--setup", "--remove")
	if exists(menu) {
		t.Error("uninstalling left the menu")
	}
	if _, err := registry.OpenKey(registry.CURRENT_USER, explorerSettings, registry.QUERY_VALUE); !errors.Is(err, registry.ErrNotExist) {
		t.Errorf("uninstalling left the settings key: %v", err)
	}

	// Someone's own TrunkLine key is left alone.
	own, _, err := registry.CreateKey(registry.CURRENT_USER, explorerClasses+`\*\shell\TrunkLine`, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	own.SetStringValue("MUIVerb", "Mine")
	own.Close()
	if out := run(1); !strings.Contains(out, "left as it is") {
		t.Errorf("over someone's key: %s", out)
	}
}
