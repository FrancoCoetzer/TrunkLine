package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"testing"

	"trunkline/internal/svn"
)

// Settings set higher up in the repository are inherited; the working
// copy's own win.
func TestProjectSettings(t *testing.T) {
	a, wc := testApp(t)
	run := func(dir string, args ...string) {
		t.Helper()
		if out, err := exec.Command("svn", append([]string{"--non-interactive"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("svn %v: %v\n%s", args, err, out)
		}
	}
	info, err := a.svn.Info(a.ctx, svn.Opts{}, wc)
	if err != nil {
		t.Fatal(err)
	}
	root := info.RepoRoot
	// /proj carries the issue tracker; /proj/trunk its own template.
	run(wc, "mkdir", "--parents", "-m", "layout", root+"/proj/trunk")
	run(wc, "update", "-q", wc)
	proj := filepath.Join(wc, "proj")
	run(wc, "propset", "-q", "bugtraq:url", "^/../issues/%BUGID%", proj)
	run(wc, "propset", "-q", "bugtraq:url", "https://bugs.example.org/show?id=%BUGID%", proj)
	run(wc, "propset", "-q", "bugtraq:logregex", "[Ii]ssues?:?(\\s*(,|and)?\\s*#\\d+)+\r\n(\\d+)\r\n", proj)
	run(wc, "propset", "-q", "bugtraq:message", "Issue: %BUGID%", proj)
	run(wc, "propset", "-q", "bugtraq:number", "no", proj)
	run(wc, "propset", "-q", "tsvn:logtemplate", "Summary:\n", proj)
	run(wc, "propset", "-q", "tsvn:logminsize", "20", proj)
	run(wc, "propset", "-q", "tsvn:logminsize", "10", filepath.Join(proj, "trunk"))
	run(wc, "propset", "-q", "tsvn:logtemplatecommit", "What changed:\n", filepath.Join(proj, "trunk"))
	run(wc, "commit", "-q", "-m", "settings", wc)

	trunk := filepath.Join(t.TempDir(), "trunk")
	run(wc, "checkout", "-q", root+"/proj/trunk", trunk)
	s, err := a.ProjectSettings(trunk)
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprintf("%q %q %q %v %v %q %d", s.IssueURL, s.IssueRegex, s.IssueMessage, s.IssueNumbers, s.IssueAppend,
		s.CommitTemplate, s.LogMinSize)
	want := `"https://bugs.example.org/show?id=%BUGID%" ["[Ii]ssues?:?(\\s*(,|and)?\\s*#\\d+)+" "(\\d+)"] "Issue: %BUGID%" false true "What changed:\n" 10`
	if got != want {
		t.Errorf("settings:\n got %s\nwant %s", got, want)
	}

	// An issue opens the tracker's page for it, and nothing else.
	if err := a.OpenIssue(trunk, "12 3"); err != nil || a.lastOpened != "https://bugs.example.org/show?id=12%203" {
		t.Errorf("OpenIssue: %v, opened %q", err, a.lastOpened)
	}
	// No settings: nothing to open.
	if _, err := a.ProjectSettings(wc); err != nil {
		t.Fatal(err)
	}
	if err := a.OpenIssue(wc, "1"); err == nil {
		t.Error("OpenIssue opened something without a bugtraq:url")
	}
}

func TestIssueURL(t *testing.T) {
	root := "https://svn.example.org/repos/main"
	for in, want := range map[string]string{
		"https://bugs.example.org/%BUGID%": "https://bugs.example.org/%BUGID%",
		"^/../tracker/?id=%BUGID%":         "https://svn.example.org/repos/main/../tracker/?id=%BUGID%",
		"/tracker/%BUGID%":                 "https://svn.example.org/tracker/%BUGID%",
		"https://bugs.example.org/":        "", // no %BUGID%
		"javascript:alert(%BUGID%)":        "",
		"file:///etc/%BUGID%":              "",
		"":                                 "",
	} {
		if got := issueURL(in, root); got != want {
			t.Errorf("issueURL(%q) = %q, want %q", in, got, want)
		}
	}
	s := projectSettings(map[string]string{"bugtraq:warnifnoissue": "Yes", "tsvn:logwidthmarker": "72", "tsvn:lockmsgminsize": "-3"}, root)
	if !s.IssueWarn || s.WidthMarker != 72 || s.LockMinSize != 0 || !s.IssueNumbers || !s.IssueAppend || s.IssueLabel != "Bug-ID / Issue-Nr:" {
		t.Errorf("defaults: %+v", s)
	}
}
