package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// listFiles is every file under dir, relative, with /.
func listFiles(t *testing.T, dir string) []string {
	t.Helper()
	var got []string
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			got = append(got, filepath.ToSlash(rel))
		}
		return nil
	})
	slices.Sort(got)
	return got
}

func TestIntegrateSystem(t *testing.T) {
	share := t.TempDir()
	var out strings.Builder
	if code := runIntegrate([]string{"--system", share}, &out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	got := listFiles(t, share)
	for _, want := range []string{
		"nautilus-python/extensions/trunkline.py", "nemo-python/extensions/trunkline.py", "caja-python/extensions/trunkline.py",
		"kio/servicemenus/trunkline-files.desktop", "kio/servicemenus/trunkline-folders.desktop",
		"file-manager/actions/trunkline.desktop", "file-manager/actions/trunkline-commit.desktop",
		"contractor/trunkline-commit-files.contract",
	} {
		if !slices.Contains(got, want) {
			t.Errorf("no %s in %q", want, got)
		}
	}
	for _, f := range got {
		if strings.Contains(f, "Thunar") || strings.Contains(f, "uca.xml") {
			t.Errorf("Thunar's file is the user's own, not for a package: %s", f)
		}
		b, _ := os.ReadFile(filepath.Join(share, f))
		if !strings.Contains(string(b), systemCommand) && !strings.Contains(string(b), "Type=Menu") { // a submenu runs nothing
			t.Errorf("%s doesn't run %s", f, systemCommand)
		}
	}
	if dataHomeOverride != "" {
		t.Error("dataHome still points into the package")
	}
}

func TestIntegrateSkipsWhatThePackageHas(t *testing.T) {
	share, data := t.TempDir(), t.TempDir()
	var out strings.Builder
	if code := runIntegrate([]string{"--system", share}, &out); code != 0 {
		t.Fatalf("--system: exit %d: %s", code, out.String())
	}
	saved, savedShare := integrations, systemShare
	t.Cleanup(func() { integrations, systemShare = saved, savedShare })
	systemShare = share
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_DIRS", t.TempDir())
	// An older copy of the user's own, from before the package.
	old := byName(t, saved, "Nautilus (GNOME Files)").files([]string{"trunkline"})[0]
	if err := os.MkdirAll(filepath.Dir(old.path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old.path, old.content, 0o644); err != nil {
		t.Fatal(err)
	}
	integrations = nil
	for _, name := range []string{"Nautilus (GNOME Files)", "Thunar (XFCE)"} {
		in := byName(t, saved, name)
		in.present = func() bool { return true }
		integrations = append(integrations, in)
	}
	out.Reset()
	if code := runIntegrate(nil, &out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	if !strings.Contains(out.String(), "Nautilus (GNOME Files): installed for everyone by the TrunkLine package; removed your own copy") {
		t.Errorf("output:\n%s", out.String())
	}
	if _, err := os.Stat(old.path); !os.IsNotExist(err) {
		t.Errorf("the user's own copy is still there: %v", err)
	}
	if !strings.Contains(out.String(), "Thunar (XFCE): wrote") {
		t.Errorf("Thunar (user only) not written:\n%s", out.String())
	}
}
