package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"trunkline/internal/logcache"
	"trunkline/internal/svn"
)

// History's search through the saved log gives what svn's own search gives,
// and sees commits made after the log was saved.
func TestLogSearchCached(t *testing.T) {
	a, wc := testApp(t)
	cache := t.TempDir()
	commit := func(file, msg string) {
		t.Helper()
		put(t, filepath.Join(wc, file))
		if _, err := a.Commit(wc, msg, []string{file}, CommitOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	commit("motor.c", "Add the motor driver")
	commit("imu.c", "Fix IMU drift")
	info, err := a.svn.Info(a.ctx, svn.Opts{}, wc)
	if err != nil {
		t.Fatal(err)
	}
	search := func(target, q string) string {
		t.Helper()
		es, err := a.Log(target, 0, 100, q)
		if err != nil {
			t.Fatal(err)
		}
		var r []int
		for _, e := range es {
			r = append(r, e.Revision)
		}
		return fmt.Sprint(r)
	}
	compare := func(q string) {
		t.Helper()
		a.logs = nil
		want := search(info.URL, q)
		a.logs = logcache.New(cache)
		if got := search(info.URL, q); got != want {
			t.Errorf("search %q: cached %s, svn %s", q, got, want)
		}
	}
	compare("motor")
	compare("imu.c")
	commit("speed.c", "motor: limit the speed")
	compare("motor") // r3 comes from the server, the rest from the saved log
	compare("nothing")
	files, _ := filepath.Glob(filepath.Join(cache, "*", "*.jsonl.gz"))
	if len(files) != 1 {
		t.Errorf("saved logs: %v, want one", files)
	}

	// A working copy path isn't cached (svn is asked as before).
	empty := t.TempDir()
	a.logs = logcache.New(empty)
	if got := search(wc, "motor"); got != "[3 1]" {
		t.Errorf("working copy search = %s", got)
	}
	if ents, _ := os.ReadDir(empty); len(ents) != 0 {
		t.Errorf("a working copy path was cached: %v", ents)
	}
}
