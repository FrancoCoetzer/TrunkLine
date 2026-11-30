package svn

import (
	"fmt"
	"testing"
)

// A long history: the graph keeps the newest commits and the ones that show
// its shape; the rest become counted gaps.
func TestGraphTrim(t *testing.T) {
	var log []LogEntry
	add := func(rev int, paths ...ChangedPath) {
		log = append(log, LogEntry{Commit: Commit{Revision: rev}, Paths: paths})
	}
	for r := 1; r <= 1000; r++ {
		switch {
		case r == 1:
			add(r, ChangedPath{Path: "/trunk", Action: "A"})
		case r == 100: // a branch from trunk@98
			add(r, ChangedPath{Path: "/branches/b", Action: "A", CopyFrom: "/trunk", CopyRev: 98})
		case r > 100 && r <= 150:
			add(r, ChangedPath{Path: "/branches/b/f", Action: "M"})
		case r == 200: // a tag of trunk@199
			add(r, ChangedPath{Path: "/tags/v1", Action: "A", CopyFrom: "/trunk", CopyRev: 199})
		case r == 600: // the branch deleted
			add(r, ChangedPath{Path: "/branches/b", Action: "D"})
		default:
			add(r, ChangedPath{Path: "/trunk/f", Action: "M"})
		}
	}
	g := BuildGraph("", log)
	// r700 merged the branch (up to r150) into trunk.
	g.AddMerges("", "/trunk", map[int][]ChangedPath{700: {{Path: "/branches/b/f", CopyRev: 150}}})
	total := len(g.Commits)
	g.Trim(50)

	var kept []int
	shown, skipped := 0, 0
	for i, c := range g.Commits {
		if c.Skipped > 0 {
			if c.Lane != -1 || c.Oldest > c.Rev || (i > 0 && g.Commits[i-1].Skipped > 0) {
				t.Errorf("bad gap row %+v", c)
			}
			skipped += c.Skipped
			continue
		}
		shown++
		if c.Rev <= 950 {
			kept = append(kept, c.Rev)
		}
	}
	if shown+skipped != total {
		t.Errorf("%d shown + %d skipped, want %d commits", shown, skipped, total)
	}
	if shown < 50 || g.Commits[49].Rev != 951 {
		t.Errorf("the newest 50 aren't all shown: row 49 is %+v", g.Commits[49])
	}
	// The merge (700 into trunk, from 150), the deletion (600), the tagged
	// commit (199), the branch's first commit (100) and where it came from
	// (98), and trunk's first (1).
	if got := fmt.Sprint(kept); got != "[700 600 199 150 100 98 1]" {
		t.Errorf("kept %s", got)
	}
	// A short history is left as it is.
	g = BuildGraph("", log[:40])
	g.Trim(50)
	if len(g.Commits) != 40 {
		t.Errorf("a short history was trimmed to %d rows", len(g.Commits))
	}
}
