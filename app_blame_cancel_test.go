package main

import (
	"path/filepath"
	"testing"
	"time"
)

// Closing the blame window stops svn: the blame running ends as canceled.
func TestCancelBlame(t *testing.T) {
	a, wc := testApp(t)
	put(t, filepath.Join(wc, "a.c"))
	if _, err := a.Commit(wc, "a", []string{"a.c"}, CommitOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.BlameFile(wc, "a.c"); err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			a.mu.Lock()
			running := len(a.blames) > 0
			a.mu.Unlock()
			if running {
				a.CancelBlame()
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
	_, err := a.BlameFile(wc, "a.c")
	ae, ok := err.(*appError)
	if !ok || ae.Kind != "canceled" {
		t.Errorf("canceled blame: %v", err)
	}
	a.CancelBlame() // nothing running: nothing happens
}
