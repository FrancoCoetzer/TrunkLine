package logcache

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"trunkline/internal/svn"
)

// fakeRepo is a repository's log, and the svn calls made of it.
type fakeRepo struct {
	uuid    string
	entries []svn.LogEntry // oldest first
	calls   []string
}

func (f *fakeRepo) add(msg string) {
	r := len(f.entries) + 1
	f.entries = append(f.entries, svn.LogEntry{
		Commit:  svn.Commit{Revision: r, Author: "ann", Date: time.Date(2026, 1, 1, 0, 0, r, 0, time.UTC)},
		Message: msg,
		Paths:   []svn.ChangedPath{{Path: "/trunk/f" + strconv.Itoa(r), Action: "A", Kind: "file"}},
	})
}

func (f *fakeRepo) Info(target string) (*svn.Info, error) {
	f.calls = append(f.calls, "info")
	return &svn.Info{URL: target, RepoRoot: "https://example.org/repo", UUID: f.uuid}, nil
}

func (f *fakeRepo) LogRange(target, newest, oldest string) ([]svn.LogEntry, error) {
	f.calls = append(f.calls, newest+":"+oldest)
	lo, _ := strconv.Atoi(oldest)
	var res []svn.LogEntry
	for i := len(f.entries) - 1; i >= 0; i-- {
		if f.entries[i].Revision >= lo {
			res = append(res, f.entries[i])
		}
	}
	return res, nil
}

// tt reads a search's results as revision numbers.
type tt struct{ *testing.T }

func (t tt) revs(es []svn.LogEntry, err error) string {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	var r []int
	for _, e := range es {
		r = append(r, e.Revision)
	}
	return fmt.Sprint(r)
}

const trunk = "https://example.org/repo/trunk"

func TestSearch(t *testing.T) {
	dir := t.TempDir()
	repo := &fakeRepo{uuid: "1234-abcd"}
	for _, m := range []string{"motor driver", "fix drift", "motor: stop", "docs"} {
		repo.add(m)
	}
	c := New(dir)
	check := func(search string, from, limit int, want string, calls ...string) {
		t.Helper()
		repo.calls = nil
		if got := (tt{t}).revs(c.Search(repo, trunk, from, limit, search)); got != want {
			t.Errorf("search %q from %d = %s, want %s", search, from, got, want)
		}
		if fmt.Sprint(repo.calls) != fmt.Sprint(calls) {
			t.Errorf("search %q asked svn %v, want %v", search, repo.calls, calls)
		}
	}
	// The first search fetches it all; the next only what's new.
	check("motor", 0, 100, "[3 1]", "info", "HEAD:1")
	check("MOTOR", 0, 100, "[3 1]", "HEAD:4")
	repo.add("motor speed")
	check("motor", 0, 100, "[5 3 1]", "HEAD:4")
	check("motor", 0, 1, "[5]", "HEAD:5")     // limit: results, not revisions searched
	check("motor", 4, 100, "[3 1]", "HEAD:5") // from: the revisions before
	check("f2", 0, 100, "[2]", "HEAD:5")      // changed paths are searched too

	// Saved: a new session (a new Cache) reads it and only asks what's new.
	repo.add("motor again")
	c = New(dir)
	check("motor", 0, 100, "[6 5 3 1]", "info", "HEAD:5")
	c = New(dir)
	check("motor", 0, 100, "[6 5 3 1]", "info", "HEAD:6")

	// The newest saved revision isn't what the server says (a reloaded
	// repository): it's all fetched again.
	repo.entries[5].Message = "edited"
	check("motor", 0, 100, "[5 3 1]", "HEAD:6", "HEAD:1")

	// Too old: fetched again in full, so edited messages show up.
	repo.entries[0].Message = "edited too"
	c.now = func() time.Time { return time.Now().Add(MaxAge + time.Hour) }
	check("motor", 0, 100, "[5 3]", "HEAD:1")
	check("motor", 0, 100, "[5 3]", "HEAD:6")
}

func TestDamagedFile(t *testing.T) {
	dir := t.TempDir()
	repo := &fakeRepo{uuid: "u1"}
	repo.add("one")
	repo.add("two")
	if got := (tt{t}).revs(New(dir).Search(repo, trunk, 0, 100, "o")); got != "[2 1]" {
		t.Fatalf("first search = %s", got)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "u1", "*.jsonl.gz"))
	if len(files) != 1 {
		t.Fatalf("saved files: %v", files)
	}
	// Cut off halfway through: thrown away and fetched again.
	b, _ := os.ReadFile(files[0])
	if err := os.WriteFile(files[0], b[:len(b)/2], 0o600); err != nil {
		t.Fatal(err)
	}
	repo.calls = nil
	if got := (tt{t}).revs(New(dir).Search(repo, trunk, 0, 100, "o")); got != "[2 1]" {
		t.Errorf("after damage = %s", got)
	}
	if fmt.Sprint(repo.calls) != "[info HEAD:1]" {
		t.Errorf("after damage asked %v", repo.calls)
	}
	// Appended updates are read back (one gzip member each).
	repo.add("three")
	_ = (tt{t}).revs(New(dir).Search(repo, trunk, 0, 100, "o"))
	f, _ := os.Open(files[0])
	defer f.Close()
	br := bufio.NewReader(f)
	z, err := gzip.NewReader(br)
	if err != nil {
		t.Fatal(err)
	}
	members := 0
	for {
		z.Multistream(false)
		if _, err := io.Copy(io.Discard, z); err != nil {
			t.Fatal(err)
		}
		members++
		if z.Reset(br) != nil {
			break
		}
	}
	if members != 2 {
		t.Errorf("gzip members = %d, want 2 (the fetch and one update)", members)
	}
}

func TestNotASearch(t *testing.T) {
	if _, err := New(t.TempDir()).Search(&fakeRepo{uuid: "u"}, trunk, 0, 10, " ** "); err == nil {
		t.Error("only stars: want an error (the caller pages the log instead)")
	}
}
