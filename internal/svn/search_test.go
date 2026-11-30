package svn

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestLogMatcherMatchesSvn searches one repository with svn log --search and
// with LogMatcher over the whole log: both must keep the same revisions.
func TestLogMatcherMatchesSvn(t *testing.T) {
	c, root, _ := newRepo(t)
	ctx := context.Background()
	// The message from a file, as the app does: svn.exe reads its arguments
	// in Windows' ANSI code page, which has no 🚀.
	commit := func(author, msg string, args ...string) {
		t.Helper()
		f := filepath.Join(t.TempDir(), "msg")
		if err := os.WriteFile(f, []byte(msg), 0o600); err != nil {
			t.Fatal(err)
		}
		a := append([]string{"--username", author, "-F", f, "--encoding", "UTF-8"}, args...)
		if _, err := c.run(ctx, Opts{}, nil, a...); err != nil {
			t.Fatal(err)
		}
	}
	// Each commit makes a folder (or copies one) with a message to search.
	n := 0
	mk := func(author, msg string) {
		n++
		commit(author, msg, "mkdir", "--", fmt.Sprintf("%s/trunk/d%02d", root, n))
	}
	mk("franco", "Add the motor driver")
	mk("Zoë", "Fix IMU drift\nline two")
	mk("ALICE", "Café crème")
	mk("franco", "Straße and İstanbul, ISTANBUL")
	mk("franco", "a*b literal star and a\\b backslash")
	mk("franco", "ﬁle ligature, ΣΑΣ and ω")
	mk("franco", "[bracket] text")
	mk("franco", "emoji 🚀 launch")
	mk("franco", "")
	commit("bob", "odd paths", "mkdir", "--", root+"/trunk/ctrl [v2]", root+"/trunk/Résumé dir")
	commit("bob", "branch it", "copy", "--", root+"/trunk", root+"/branches/copy")

	all, err := c.LogRange(ctx, Opts{}, root, "HEAD", "1")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		"motor", "MOTOR", "imu", "line two", "Fix*drift", "fix*", "*drift", "Fix*", "?ix", "?otor",
		"cafe", "CAFÉ", "creme", "strasse", "STRASSE", "Straße", "istanbul", "İstanbul",
		"zoe", "Zoë", "alice", "bob", "FRANCO",
		"file", "ﬁle", "σας", "ΣΑΣ", "Ω", "🚀", "launch",
		"[mf]otor", "*[mf]otor*", "*[!m]otor*", "*[^m]otor*", "*[a-c]af*", "*[]x]*", "*[*",
		"a*b", "*a\\*b*", "a\\b", "\\", "[bracket]", "[", "]", "bracket]",
		"T", "Z", "2026", "*T*Z", ":", "-", "trunk/d03", "/branches/copy", "ctrl [v2]", "résumé", "resume dir",
		"*", "**", "?", "nothing at all",
	} {
		// svn.exe takes its arguments in Windows' ANSI code page: characters
		// outside it are refused (E721113) or quietly changed (Ω to ?, which
		// matches everything), depending on the build. svn can't be the
		// yardstick for those there; Linux checks them.
		if runtime.GOOS == "windows" && !isASCII([]byte(q)) {
			t.Logf("not compared on Windows: %q", q)
			continue
		}
		want, err := c.LogSearch(ctx, Opts{}, root, 0, MaxSearchResults, q)
		if err != nil {
			// svn.exe can't take some patterns as arguments: it reads them in
			// Windows' ANSI code page (no 🚀 or İ) and expands wildcards
			// (a lone ? matches "."). The saved log, which History searches,
			// never passes them to svn.
			if runtime.GOOS == "windows" {
				t.Logf("svn.exe can't search for %q: %v", q, err)
				continue
			}
			t.Fatalf("svn log --search %q: %v", q, err)
		}
		m := NewLogMatcher(q)
		var got []int
		for _, e := range all {
			if m.Match(e) {
				got = append(got, e.Revision)
			}
		}
		var w []int
		for _, e := range want {
			w = append(w, e.Revision)
		}
		if fmt.Sprint(got) != fmt.Sprint(w) {
			t.Errorf("search %q: LogMatcher %v, svn %v", q, got, w)
		}
	}
}

func TestFnmatch(t *testing.T) {
	for _, c := range []struct {
		p, s string
		want bool
	}{
		{"abc", "abc", true}, {"abc", "abcd", false}, {"a*", "a", true}, {"*c", "abc", true},
		{"a*c", "a/b\nc", true}, {"a?c", "abc", true}, {"a?c", "ac", false},
		{"[ab]x", "bx", true}, {"[!ab]x", "bx", false}, {"[^ab]x", "cx", true}, {"[a-c]", "b", true},
		{"[]]", "]", true}, {"[", "[", true}, {"a[", "a[", true}, {"\\*", "*", true}, {"\\*", "x", false},
		{"*a*a*a*", "aaaa", true}, {"*a*a*b", "aaaa", false},
	} {
		if got := fnmatch([]rune(c.p), []rune(c.s)); got != c.want {
			t.Errorf("fnmatch(%q, %q) = %v", c.p, c.s, got)
		}
	}
}
