package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"trunkline/internal/update"
)

// In a Flatpak or snap, the menus go to the user's real ~/.local/share and
// ~/.config, for every file manager (the sandbox can't see which the host
// has), and Thunar's only into a uca.xml the user already has.
func TestIntegrateSandboxed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Linux only (and Windows finds the home folder through USERPROFILE, not HOME)")
	}
	saved := update.Install
	t.Cleanup(func() { update.Install = saved })
	for _, kind := range []string{"flatpak", "snap"} {
		t.Run(kind, func(t *testing.T) {
			update.Install = kind
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_DATA_HOME", filepath.Join(t.TempDir(), "sandbox-data")) // the sandbox's own: not used
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), "sandbox-config"))
			if kind == "snap" {
				t.Setenv("HOME", filepath.Join(t.TempDir(), "snap", "trunkline", "1")) // a snap's own $HOME
				t.Setenv("SNAP_REAL_HOME", home)
			}
			var out strings.Builder
			if code := runIntegrate(nil, &out); code != 0 {
				t.Fatalf("exit %d: %s", code, out.String())
			}
			for _, rel := range []string{".local/share/nautilus-python/extensions/trunkline.py",
				".local/share/nemo-python/extensions/trunkline.py", ".local/share/kio/servicemenus/trunkline-files.desktop",
				".local/share/file-manager/actions/trunkline.desktop", ".local/share/contractor/trunkline-open-folders.contract"} {
				if _, err := os.Stat(filepath.Join(home, rel)); err != nil {
					t.Errorf("not written: ~/%s (%v)\n%s", rel, err, out.String())
				}
			}
			uca := filepath.Join(home, ".config", "Thunar", "uca.xml")
			if _, err := os.Stat(uca); !os.IsNotExist(err) {
				t.Errorf("made a uca.xml with no system copy to start from: %v", err)
			}
			// With the user's own uca.xml, Thunar's menu is merged in.
			if err := os.MkdirAll(filepath.Dir(uca), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(uca, []byte(userUCA), 0o644); err != nil {
				t.Fatal(err)
			}
			out.Reset()
			if code := runIntegrate(nil, &out); code != 0 {
				t.Fatalf("again: exit %d: %s", code, out.String())
			}
			if b, _ := os.ReadFile(uca); !strings.Contains(string(b), thunarID) || !strings.Contains(string(b), "1764300000000000-1") {
				t.Errorf("Thunar: %s", b)
			}
			if !strings.Contains(out.String(), "nautilus -q (it needs python3-nautilus") {
				t.Errorf("no sandbox note:\n%s", out.String())
			}
		})
	}
}
