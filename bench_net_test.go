//go:build bench

package main

// The big repository over a slow link: make bench-net. svnserve serves the
// benchmark's repository through a proxy that delays every byte by half of
// BENCH_RTT each way (default 50 ms) and caps the speed at BENCH_MBIT
// (default 20 Mbit/s): an office VPN, roughly. Times the calls History and
// Blame make on a repository URL (no working copy: checking out 50000 files
// over it would take a while and isn't what's measured).

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"trunkline/internal/config"
	"trunkline/internal/logcache"
	"trunkline/internal/svn"
)

// slowProxy forwards connections on ln to target, with a delay each way
// and a speed limit.
func slowProxy(ln net.Listener, target string, delay time.Duration, bytesPerSec float64) {
	pipe := func(src, dst net.Conn) {
		type chunk struct {
			b   []byte
			due time.Time
		}
		q := make(chan chunk, 4096)
		go func() {
			for c := range q {
				time.Sleep(time.Until(c.due))
				if _, err := dst.Write(c.b); err != nil {
					break
				}
			}
			dst.Close()
		}()
		next := time.Now() // when the link is free to send more
		for {
			b := make([]byte, 16<<10)
			n, err := src.Read(b)
			if n > 0 {
				next = maxTime(next, time.Now()).Add(time.Duration(float64(n) / bytesPerSec * float64(time.Second)))
				time.Sleep(time.Until(next))
				q <- chunk{b[:n], time.Now().Add(delay)}
			}
			if err != nil {
				close(q)
				return
			}
		}
	}
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		s, err := net.Dial("tcp", target)
		if err != nil {
			c.Close()
			continue
		}
		go pipe(c, s)
		go pipe(s, c)
	}
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func freePort(t *testing.T) string {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

func TestBigRepoNetwork(t *testing.T) {
	revs, files := benchEnv("BENCH_REVS", 100000), benchEnv("BENCH_FILES", 50000)
	rtt := time.Duration(benchEnv("BENCH_RTT", 50)) * time.Millisecond
	mbit := benchEnv("BENCH_MBIT", 20)
	c, err := svn.Find()
	if err != nil {
		t.Skip(err)
	}
	if _, err := exec.LookPath("svnserve"); err != nil {
		t.Skip("svnserve not installed")
	}
	dir, _ := filepath.Abs(filepath.Join("build", "bench", fmt.Sprintf("%d-%d", revs, files)))
	benchRepo(t, dir, revs, files)

	port := freePort(t)
	srv := exec.Command("svnserve", "--foreground", "-d", "--listen-host", "127.0.0.1", "--listen-port", port, "-r", dir)
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Process.Kill()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go slowProxy(ln, "127.0.0.1:"+port, rtt/2, float64(mbit)*1e6/8)
	url := "svn://" + ln.Addr().String() + "/repo/trunk"
	ctx := context.Background()
	for i := 0; ; i++ { // svnserve takes a moment to listen
		if _, err := c.Info(ctx, svn.Opts{}, url); err == nil {
			break
		} else if i == 50 {
			t.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond)
	}

	cfg, err := config.Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := &App{ctx: ctx, cfg: cfg, svn: c, creds: map[string]svn.Creds{}, noEvents: true}
	var b strings.Builder
	fmt.Fprintf(&b, "\n%d revisions over svn://, %v round trip, %d Mbit/s, svn %s\n\n| What | Time | Result |\n|---|---:|---|\n", revs, rtt, mbit, svnVersion(c))
	run := func(what string, f func() (string, error)) {
		began := time.Now()
		note, err := f()
		if err != nil {
			t.Errorf("%s: %v", what, err)
			return
		}
		fmt.Fprintf(&b, "| %s | %s | %s |\n", what, time.Since(began).Round(time.Millisecond), note)
	}
	n := func(k int, what string) string { return strconv.Itoa(k) + " " + what }
	log := func(target string, from, limit int, search string) func() (string, error) {
		return func() (string, error) {
			e, err := a.Log(target, from, limit, search)
			return n(len(e), "entries"), err
		}
	}
	run("History: first page (100)", log(url, 0, 100, ""))
	run(fmt.Sprintf("History: a page %d back", revs/2), log(url, revs/2, 100, ""))
	run("History: search with svn (as before)", log(url, 0, 200, "calibration"))
	saved := t.TempDir()
	a.logs = logcache.New(saved)
	run("History: search, first time (saves the log)", log(url, 0, 200, "calibration"))
	run("History: search, saved log", log(url, 0, 200, "calibration"))
	run("History: search, saved log, no match", log(url, 0, 200, "no such words"))
	a.logs = logcache.New(saved)
	run("History: search, saved log (new session)", log(url, 0, 200, "calibration"))
	run("History of hot.c (first page)", log(url+"/src/hot.c", 0, 100, ""))
	run(fmt.Sprintf("Blame hot.c (%d changes)", revs/50), func() (string, error) {
		r, err := a.BlameURL(url + "/src/hot.c")
		if err != nil {
			return "", err
		}
		return n(len(r.Lines), "lines"), nil
	})
	t.Log(b.String())
}
