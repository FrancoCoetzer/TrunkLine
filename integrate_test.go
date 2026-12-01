package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestMenuActions(t *testing.T) {
	if err := menuActionsValid(); err != nil {
		t.Fatal(err)
	}
}

// A stand-in for gi and Nautilus: enough of the API to build menus and record
// what an item runs, so the extension's logic runs without Nautilus.
const fakeGI = `
import sys, types
gi = types.ModuleType("gi")
gi.require_version = lambda ns, v: None
repo = types.ModuleType("gi.repository")
class GObject: pass
class MenuItem:
    def __init__(self, name, label, icon=None):
        self.name, self.label, self.icon, self.submenu, self.handler = name, label, icon, None, None
    def connect(self, signal, fn): self.handler = fn
    def set_submenu(self, m): self.submenu = m
class Menu:
    def __init__(self): self.items = []
    def append_item(self, i): self.items.append(i)
class Column:
    def __init__(self, name, attribute, label, description): self.name, self.attribute, self.label = name, attribute, label
ran = []
idle = []  # GLib.idle_add's queue: the test runs it, as the main loop would
class SpawnFlags: SEARCH_PATH = 1
repo.GObject = types.SimpleNamespace(GObject=GObject)
for fm in ("Nautilus", "Nemo", "Caja"):
    api = types.SimpleNamespace(MenuProvider=type("MenuProvider", (), {}), MenuItem=MenuItem, Menu=Menu, Column=Column,
                                InfoProvider=type("InfoProvider", (), {}), ColumnProvider=type("ColumnProvider", (), {}))
    if fm == "Nemo":
        api.NameAndDescProvider = type("NameAndDescProvider", (), {})
    setattr(repo, fm, api)
    sys.modules["gi.repository." + fm] = api
class GLibError(Exception): pass
repo.GLib = types.SimpleNamespace(spawn_async=lambda argv, flags=0: ran.append(argv), SpawnFlags=SpawnFlags,
                                  idle_add=lambda fn, *args: idle.append((fn, args)), Error=GLibError,
                                  timeout_add_seconds=lambda s, fn: 1, source_remove=lambda i: None)
# Gio.Subprocess: runs the command at once; its result arrives through the
# idle queue, as the main loop would deliver it.
import subprocess as _sp
class Bytes:
    def __init__(self, b): self.b = b
    def get_data(self): return self.b
runs = []  # the status runs started
class Subprocess:
    @staticmethod
    def new(argv, flags):
        runs.append(argv)
        p = Subprocess()
        try:
            p.r = _sp.run(argv, capture_output=True)
        except OSError as e:
            raise GLibError(str(e))
        return p
    def communicate_async(self, stdin, cancellable, cb): idle.append((cb, (self, None)))
    def communicate_finish(self, result): return True, Bytes(self.r.stdout), None
    def get_successful(self): return self.r.returncode == 0
    def force_exit(self): pass
class SubprocessFlags: STDOUT_PIPE = 1; STDERR_SILENCE = 2
repo.Gio = types.SimpleNamespace(Subprocess=Subprocess, SubprocessFlags=SubprocessFlags)
gi.repository = repo
sys.modules.update({"gi": gi, "gi.repository": repo})
`

// The menus the extension builds for some cases, and what its items run.
const exerciseMenu = `
import importlib.util, json, sys
spec = importlib.util.spec_from_file_location("trunkline_ext", sys.argv[1])
ext = importlib.util.module_from_spec(spec); spec.loader.exec_module(ext)
class Loc:
    def __init__(self, p): self.p = p
    def get_path(self): return self.p
class F:
    def __init__(self, p, d): self.p, self.d = p, d
    def get_location(self): return Loc(self.p)
    def is_directory(self): return self.d
def labels(items):
    return [i.label for i in items[0].submenu.items] if items else []
wc, plain = sys.argv[2], sys.argv[3]
m = ext.TrunkLineMenu()
out = {
    "file": labels(m.get_file_items([F(wc + "/src/main.c", False)])),
    "old_api": labels(m.get_file_items("window", [F(wc + "/src/main.c", False)])),
    "folder": labels(m.get_file_items([F(wc + "/src", True)])),
    "background": labels(m.get_background_items(F(wc + "/src", True))),
    "plain_folder": labels(m.get_background_items(F(plain, True))),
    "plain_file": labels(m.get_file_items([F(plain + "/a.txt", False)])),
    "mixed": labels(m.get_file_items([F(wc + "/src/main.c", False), F(plain + "/a.txt", False)])),
    "remote": labels(m.get_file_items([type("R", (), {"get_location": lambda s: Loc(None), "is_directory": lambda s: False})()])),
}
items = m.get_file_items([F(wc + "/src/main.c", False), F(wc + "/-odd.c", False)])
next(i for i in items[0].submenu.items if i.label == "Commit…").handler(None)
out["ran"] = __import__("fakegi").ran
out["named"] = hasattr(m, "get_name_and_desc") and any(b.__name__ == "NameAndDescProvider" for b in type(m).__mro__)
print(json.dumps(out))
`

// The same extension serves Nautilus, Nemo and Caja.
func TestPythonExtension(t *testing.T) {
	for _, fm := range []string{"Nautilus", "Nemo", "Caja"} {
		t.Run(fm, func(t *testing.T) { testPythonExtension(t, fm) })
	}
}

func testPythonExtension(t *testing.T, fm string) {
	py, err := exec.LookPath("python3")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("needs python3 (Linux)")
	}
	dir := t.TempDir()
	wc, plain := filepath.Join(dir, "wc"), filepath.Join(dir, "plain")
	for _, d := range []string{filepath.Join(wc, ".svn"), filepath.Join(wc, "src"), plain} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	ext := filepath.Join(dir, "trunkline.py")
	write := func(name, s string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("trunkline.py", string(nautilusExtension(fm, []string{"/opt/trunk line/trunkline"})))
	write("fakegi.py", fakeGI)
	write("run.py", "import fakegi\n"+exerciseMenu)
	out, err := exec.Command(py, filepath.Join(dir, "run.py"), ext, wc, plain).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	list := func(k string) []string {
		var s []string
		for _, v := range got[k].([]any) {
			s = append(s, v.(string))
		}
		return s
	}
	for k, want := range map[string][]string{
		"file":         {"Commit…", "Show log", "Diff", "Blame", "Add", "Revert…", "Lock…", "Release lock", "Open in TrunkLine"},
		"folder":       {"Commit…", "Update", "Show log", "Add", "Revert…", "Open in TrunkLine"},
		"background":   {"Commit…", "Update", "Show log", "Revert…", "Open in TrunkLine"},
		"plain_folder": {"Check out or import…"},
		"plain_file":   nil,
		"mixed":        nil,
		"remote":       nil,
	} {
		if g := list(k); !slices.Equal(g, want) {
			t.Errorf("%s: got %q, want %q", k, g, want)
		}
	}
	if g := list("old_api"); !slices.Equal(g, list("file")) {
		t.Errorf("old API: got %q", g)
	}
	ran, _ := json.Marshal(got["ran"])
	want, _ := json.Marshal([][]string{{"/opt/trunk line/trunkline", "commit", "--", wc + "/src/main.c", wc + "/-odd.c"}})
	if string(ran) != string(want) {
		t.Errorf("ran %s, want %s", ran, want)
	}
	if named, _ := got["named"].(bool); named != (fm == "Nemo") {
		t.Errorf("listed by name in the plugin settings: %v", named)
	}
}

// The tests never read this machine's own copies for everyone: with a
// TrunkLine package installed, its menus are in /usr/share, and the menus a
// test adds for the user would be skipped as "installed for everyone". A test
// that wants copies for everyone makes its own folder (TestIntegrateSystem).
// And on Windows they test the Linux menus' files, not the Explorer menu
// (integrate_windows_test.go turns that on for itself).
func init() {
	systemShare = filepath.Join(os.TempDir(), "trunkline-tests-no-system-share")
	useExplorer = false
}

func TestIntegrate(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	saved := integrations
	t.Cleanup(func() { integrations = saved })
	integrations = []integration{saved[0]}
	integrations[0].present = func() bool { return true }
	p := integrations[0].files(nil)[0].path

	var out strings.Builder
	if code := runIntegrate(nil, &out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	b, err := os.ReadFile(p)
	if err != nil || !strings.Contains(string(b), writtenBy) || strings.Contains(string(b), "__ACTIONS__") {
		t.Fatalf("wrote %q (%v)", b, err)
	}
	// Run again: replaces its own file.
	if code := runIntegrate(nil, &out); code != 0 {
		t.Fatalf("again: exit %d: %s", code, out.String())
	}
	out.Reset()
	if code := runIntegrate([]string{"--remove"}, &out); code != 0 || !strings.Contains(out.String(), "removed") {
		t.Fatalf("remove: exit %d: %s", code, out.String())
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("still there: %v", err)
	}
	out.Reset()
	runIntegrate([]string{"--remove"}, &out)
	if !strings.Contains(out.String(), "No TrunkLine menus to remove") {
		t.Errorf("nothing to remove: %s", out.String())
	}
	// Someone else's trunkline.py stays.
	if err := os.WriteFile(p, []byte("# mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := runIntegrate(nil, &out); code == 0 {
		t.Error("overwrote a file it didn't write")
	}
	if b, _ := os.ReadFile(p); string(b) != "# mine\n" {
		t.Errorf("changed to %q", b)
	}
}

func TestDolphinMenus(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	files := dolphinMenus([]string{"/opt/trunk line/trunkline"})
	want := map[string][2]string{ // file: MimeType, Actions
		"trunkline-files.desktop":   {"all/allfiles;", "commit;log;diff;blame;add;revert;lock;unlock;open;"},
		"trunkline-folders.desktop": {"inode/directory;", "commit;update;log;add;revert;open;"},
	}
	for _, f := range files {
		w, ok := want[filepath.Base(f.path)]
		if !ok || filepath.Base(filepath.Dir(f.path)) != "servicemenus" {
			t.Errorf("unexpected file %s", f.path)
			continue
		}
		s := string(f.content)
		for _, line := range []string{"Type=Service", "MimeType=" + w[0], "Actions=" + w[1], "X-KDE-Submenu=TrunkLine",
			"Name=Commit…", `Exec="/opt/trunk line/trunkline" commit -- %F`} {
			if !strings.Contains(s, "\n"+line+"\n") {
				t.Errorf("%s: no line %q in\n%s", f.path, line, s)
			}
		}
		if f.mode&0o111 == 0 {
			t.Errorf("%s: not executable (KF6 skips it)", f.path)
		}
	}
}

func TestExecArg(t *testing.T) {
	for in, want := range map[string]string{
		"/usr/bin/trunkline": "/usr/bin/trunkline",
		"/a b/trunkline":     `"/a b/trunkline"`,
		"/opt/$x":            `"/opt/\\$x"`,
		`/a\b`:               `"/a\\\\b"`,
		"/50%/t":             "/50%%/t",
		"":                   `""`,
	} {
		if got := execArg(in); got != want {
			t.Errorf("execArg(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestIntegrateDolphin(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	saved := integrations
	t.Cleanup(func() { integrations = saved })
	integrations = []integration{byName(t, saved, "Dolphin (KDE)")}
	integrations[0].present = func() bool { return true }
	var out strings.Builder
	if code := runIntegrate(nil, &out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	for _, f := range integrations[0].files(nil) {
		fi, err := os.Stat(f.path)
		if err != nil || runtime.GOOS != "windows" && fi.Mode().Perm() != 0o755 { // Windows has no mode bits
			t.Errorf("%s: %v %v", f.path, fi, err)
		}
	}
	out.Reset()
	if code := runIntegrate([]string{"--remove"}, &out); code != 0 || strings.Count(out.String(), ".desktop") != 2 {
		t.Errorf("remove: exit %d: %s", code, out.String())
	}
}

func byName(t *testing.T, list []integration, name string) integration {
	for _, in := range list {
		if in.name == name {
			return in
		}
	}
	t.Fatalf("no integration %q", name)
	return integration{}
}

func TestIntegratePaths(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	for name, want := range map[string]string{
		"Nautilus (GNOME Files)": "nautilus-python",
		"Nemo (Cinnamon)":        "nemo-python",
		"Caja (MATE)":            "caja-python",
	} {
		f := byName(t, integrations, name).files([]string{"trunkline"})
		if len(f) != 1 || f[0].path != filepath.Join(data, want, "extensions", "trunkline.py") {
			t.Errorf("%s: %+v", name, f)
			continue
		}
		fm := strings.Fields(name)[0]
		if !strings.Contains(string(f[0].content), `FILE_MANAGER = "`+fm+`"`) {
			t.Errorf("%s: not made for %s", name, fm)
		}
	}
}

// What the status part of the extension shows for a real working copy.
const exerciseStatus = `
import fakegi, importlib.util, json, os, sys, time
spec = importlib.util.spec_from_file_location("trunkline_ext", sys.argv[1])
ext = importlib.util.module_from_spec(spec); spec.loader.exec_module(ext)
wc, outside = sys.argv[2], sys.argv[3]
class Loc:
    def __init__(s, p): s.p = p
    def get_path(s): return s.p
class F:
    def __init__(s, p, d): s.p, s.d, s.emblems, s.attrs, s.invalid = p, d, [], {}, 0
    def get_location(s): return Loc(s.p)
    def is_directory(s): return s.d
    def add_emblem(s, e): s.emblems.append(e)
    def add_string_attribute(s, k, v): s.attrs[k] = v
    def invalidate_extension_info(s): s.invalid += 1
names = json.loads(sys.argv[4])  # name -> is it a folder
files = {n: F(os.path.normpath(os.path.join(wc, n)), d) for n, d in names.items()}
st = ext.TrunkLineStatus()
show = lambda: {n: [f.emblems, f.attrs.get("trunkline_svn")] for n, f in files.items()}
for f in files.values():
    st.update_file_info(f)
first = show()
deadline = time.time() + 60  # the thread's svn status, then the main loop
while not fakegi.idle and time.time() < deadline:
    time.sleep(0.05)
while fakegi.idle:
    fn, args = fakegi.idle.pop(0); fn(*args)
asked_again = sorted(n for n, f in files.items() if f.invalid)
for f in files.values():
    f.emblems, f.attrs = [], {}
    st.update_file_info(f)
after = show()
runs_first = len(fakegi.runs)
o = F(outside, False); st.update_file_info(o)
cols = [(c.name, c.attribute, c.label) for c in st.get_columns()]
# A change after that: the file is shown again (as the file manager does when
# it changes), told the old status at once, and asked again once a new run is back.
ext.REFRESH = 0
with open(os.path.join(wc, "clean.txt"), "a") as fh:
    fh.write("changed\n")
c = files["clean.txt"]; c.emblems, c.attrs, c.invalid = [], {}, 0
st.update_file_info(c)
told_at_once = c.attrs.get("trunkline_svn")
while fakegi.idle:
    fn, args = fakegi.idle.pop(0); fn(*args)
asked_after_change = c.invalid
c.emblems, c.attrs = [], {}
st.update_file_info(c)
print(json.dumps({"first": first, "asked_again": asked_again, "after": after, "outside": [o.emblems, o.attrs],
                  "columns": cols, "runs_first": runs_first, "told_at_once": told_at_once,
                  "asked_after_change": asked_after_change, "after_change": [c.emblems, c.attrs.get("trunkline_svn")]}))
`

func TestPythonStatus(t *testing.T) {
	py, err := exec.LookPath("python3")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("needs python3 (Linux)")
	}
	dir := t.TempDir()
	run := func(cwd string, args ...string) {
		t.Helper()
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = cwd
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	put := func(p, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	repo := filepath.Join(dir, "repo")
	url := "file://" + repo
	wc, wc2 := filepath.Join(dir, "wc"), filepath.Join(dir, "wc2")
	run(dir, "svnadmin", "create", repo)
	run(dir, "svn", "checkout", "-q", url, wc)
	for _, f := range []string{"clean.txt", "mod.txt", "sub/deep.txt", "lock.txt", "conf.txt", "quiet/q.txt"} {
		put(filepath.Join(wc, f), "one\n")
	}
	run(wc, "svn", "add", "-q", "clean.txt", "mod.txt", "sub", "lock.txt", "conf.txt", "quiet")
	run(wc, "svn", "commit", "-q", "-m", "files")
	// A conflict: another working copy commits a change to conf.txt first.
	run(dir, "svn", "checkout", "-q", url, wc2)
	put(filepath.Join(wc2, "conf.txt"), "theirs\n")
	run(wc2, "svn", "commit", "-q", "-m", "theirs")
	put(filepath.Join(wc, "conf.txt"), "mine\n")
	run(wc, "svn", "update", "-q", "--accept", "postpone")
	put(filepath.Join(wc, "mod.txt"), "two\n")
	put(filepath.Join(wc, "sub/deep.txt"), "two\n")
	put(filepath.Join(wc, "added.txt"), "new\n")
	run(wc, "svn", "add", "-q", "added.txt")
	put(filepath.Join(wc, "new.txt"), "new\n")
	put(filepath.Join(wc, "newdir/child.txt"), "new\n")
	run(wc, "svn", "lock", "-q", "lock.txt")

	names := map[string]bool{".": true, "clean.txt": false, "mod.txt": false, "sub": true, "sub/deep.txt": false,
		"added.txt": false, "new.txt": false, "newdir": true, "newdir/child.txt": false, "lock.txt": false,
		"conf.txt": false, "quiet": true}
	ext := filepath.Join(dir, "trunkline.py")
	if err := os.WriteFile(ext, nautilusExtension("Nautilus", []string{"trunkline"}), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "fakegi.py"), []byte(fakeGI), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "status.py"), []byte(exerciseStatus), 0o644)
	js, _ := json.Marshal(names)
	out, err := exec.Command(py, filepath.Join(dir, "status.py"), ext, wc, filepath.Join(dir, "elsewhere.txt"), string(js)).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var got struct {
		First            map[string][]any
		AskedAgain       []string `json:"asked_again"`
		After            map[string][]any
		Outside          []any
		Columns          [][]string
		RunsFirst        int    `json:"runs_first"`
		ToldAtOnce       string `json:"told_at_once"`
		AskedAfterChange int    `json:"asked_after_change"`
		AfterChange      []any  `json:"after_change"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for n, v := range got.First {
		if v[1] != nil {
			t.Errorf("%s: shown %v before svn status was back", n, v)
		}
	}
	if len(got.AskedAgain) != len(names) {
		t.Errorf("asked again: %q, want all %d", got.AskedAgain, len(names))
	}
	imp, ro, unr := "emblem-important", "emblem-readonly", "emblem-unreadable"
	want := map[string][2]any{
		".":                {[]string{imp}, "Changes inside"},
		"clean.txt":        {[]string{}, "Normal"},
		"mod.txt":          {[]string{imp}, "Modified"},
		"sub":              {[]string{imp}, "Changes inside"},
		"sub/deep.txt":     {[]string{imp}, "Modified"},
		"added.txt":        {[]string{}, "Added"},
		"new.txt":          {[]string{}, "Unversioned"},
		"newdir":           {[]string{}, "Unversioned"},
		"newdir/child.txt": {[]string{}, "Unversioned"},
		"lock.txt":         {[]string{ro}, "Locked"},
		"conf.txt":         {[]string{unr}, "Conflict"},
		"quiet":            {[]string{}, "Normal"},
	}
	for n, w := range want {
		g := got.After[n]
		gotE, _ := json.Marshal(g[0])
		wantE, _ := json.Marshal(w[0])
		if string(gotE) != string(wantE) || g[1] != w[1] {
			t.Errorf("%s: got %s %v, want %s %v", n, gotE, g[1], wantE, w[1])
		}
	}
	if o, _ := json.Marshal(got.Outside); string(o) != "[[],{}]" {
		t.Errorf("outside a working copy: %s", o)
	}
	if len(got.Columns) != 1 || got.Columns[0][2] != "SVN" || got.Columns[0][1] != "trunkline_svn" {
		t.Errorf("columns: %v", got.Columns)
	}
	if got.RunsFirst != 1 {
		t.Errorf("%d svn status runs for one folder, want 1", got.RunsFirst)
	}
	if got.ToldAtOnce != "Normal" || got.AskedAfterChange != 1 {
		t.Errorf("after a change: told %q at once, asked again %d times", got.ToldAtOnce, got.AskedAfterChange)
	}
	if e, _ := json.Marshal(got.AfterChange); string(e) != `[["emblem-important"],"Modified"]` {
		t.Errorf("after a change and a new run: %s", e)
	}
}
