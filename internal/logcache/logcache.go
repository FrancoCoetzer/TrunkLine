// Package logcache keeps a copy of a repository folder's log on disk, so
// History's search doesn't read all of the history from the server each
// time: svn log --search filters on the client, so every search would.
//
// The first search of a folder fetches its whole log once (what one search
// without the cache costs); after that a search only asks the server for the
// revisions since, and searches the copy the way svn would
// (svn.LogMatcher). A copy older than MaxAge is fetched again in full, so a
// log message edited on the server shows up eventually.
//
// One file per folder: <dir>/<repository UUID>/<hash of its path>.jsonl.gz,
// a header line and the entries as JSON lines; each update is appended as
// one more gzip member. Anything unreadable is thrown away and fetched again.
package logcache

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"trunkline/internal/svn"
)

// MaxAge is how long a saved log is only added to before it's fetched again.
const MaxAge = 7 * 24 * time.Hour

// keep is how many folders' logs stay in memory.
const keep = 4

// format is the file format's version, in the header.
const format = 1

// Source is what the cache asks svn (an *svn.Client with its options).
type Source interface {
	Info(target string) (*svn.Info, error)
	LogRange(target, newest, oldest string) ([]svn.LogEntry, error)
}

// Cache is the saved logs under one folder.
type Cache struct {
	dir string
	now func() time.Time // tests

	mu    sync.Mutex
	logs  []*folderLog          // in memory, the last used first
	where map[string]folderInfo // target URL -> its repository and path, this session
}

type folderInfo struct{ uuid, path string }

// folderLog is one folder's log.
type folderLog struct {
	mu      sync.Mutex
	key     string
	file    string
	loaded  bool
	built   time.Time      // when the whole log was last fetched
	entries []svn.LogEntry // newest first
}

type header struct {
	Format int       `json:"format"`
	UUID   string    `json:"uuid"`
	Path   string    `json:"path"`
	Built  time.Time `json:"built"`
}

// New is the cache in dir (created when first written).
func New(dir string) *Cache {
	return &Cache{dir: dir, now: time.Now, where: map[string]folderInfo{}}
}

// Dir is the usual place: TrunkLine's folder in the user's cache folder.
func Dir() (string, error) {
	d, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "trunkline", "log"), nil
}

// Search is svn.LogSearch for a repository URL, answered from the saved log
// after bringing it up to date: the revisions from from (0: the newest) back
// whose author, date, message or changed paths match search, at most limit
// (and at most svn.MaxSearchResults).
func (c *Cache) Search(src Source, target string, from, limit int, search string) ([]svn.LogEntry, error) {
	m := svn.NewLogMatcher(search)
	if m == nil {
		return nil, errors.New("logcache: not a search")
	}
	l, err := c.folder(src, target)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := c.refresh(src, target, l); err != nil {
		return nil, err
	}
	limit = min(limit, svn.MaxSearchResults)
	res := []svn.LogEntry{}
	for _, e := range l.entries {
		if from > 0 && e.Revision > from {
			continue
		}
		if m.Match(e) {
			res = append(res, e)
			if len(res) == limit {
				break
			}
		}
	}
	return res, nil
}

// Log is target's whole log (a repository URL), newest first, brought up
// to date. The entries are shared: don't change them.
func (c *Cache) Log(src Source, target string) ([]svn.LogEntry, error) {
	l, err := c.folder(src, target)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := c.refresh(src, target, l); err != nil {
		return nil, err
	}
	return l.entries, nil
}

// folder finds target's log, in memory or (not yet read) on disk.
func (c *Cache) folder(src Source, target string) (*folderLog, error) {
	c.mu.Lock()
	where, ok := c.where[target]
	c.mu.Unlock()
	if !ok {
		info, err := src.Info(target)
		if err != nil {
			return nil, err
		}
		if info.UUID == "" || !strings.HasPrefix(info.URL, info.RepoRoot) {
			return nil, errors.New("logcache: no repository UUID for " + target)
		}
		where = folderInfo{uuid: info.UUID, path: "/" + strings.TrimLeft(info.URL[len(info.RepoRoot):], "/")}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.where[target] = where
	key := where.uuid + where.path
	for i, l := range c.logs {
		if l.key == key {
			c.logs = slices.Insert(slices.Delete(c.logs, i, i+1), 0, l)
			return l, nil
		}
	}
	sum := sha256.Sum256([]byte(where.path))
	l := &folderLog{key: key, file: filepath.Join(c.dir, safeName(where.uuid), hex.EncodeToString(sum[:12])+".jsonl.gz")}
	c.logs = slices.Insert(c.logs, 0, l)
	if len(c.logs) > keep {
		c.logs = c.logs[:keep]
	}
	return l, nil
}

// refresh brings l up to date with the repository (l.mu held).
func (c *Cache) refresh(src Source, target string, l *folderLog) error {
	if !l.loaded {
		l.read()
		l.loaded = true
	}
	if len(l.entries) > 0 && c.now().Sub(l.built) < MaxAge {
		last := l.entries[0]
		newer, err := src.LogRange(target, "HEAD", strconv.Itoa(last.Revision))
		if err != nil {
			return err
		}
		// The oldest of these is the newest we have, unchanged; otherwise the
		// history isn't the one saved (a replaced folder, a reloaded
		// repository): fetch it all again.
		if n := len(newer); n > 0 && same(newer[n-1], last) {
			if n > 1 {
				newer = newer[:n-1]
				l.entries = append(newer, l.entries...)
				l.append(newer)
			}
			return nil
		}
	}
	all, err := src.LogRange(target, "HEAD", "1")
	if err != nil {
		return err
	}
	l.entries, l.built = all, c.now()
	l.write(l.key)
	return nil
}

// same tells whether two entries are the same revision as svn reported it.
func same(a, b svn.LogEntry) bool {
	return a.Revision == b.Revision && a.Author == b.Author && a.Date.Equal(b.Date) &&
		a.Message == b.Message && len(a.Paths) == len(b.Paths)
}

// read loads l's file, if there is a good one.
func (l *folderLog) read() {
	f, err := os.Open(l.file)
	if err != nil {
		return
	}
	defer f.Close()
	z, err := gzip.NewReader(f) // reads every member, one after the other
	if err != nil {
		return
	}
	r := bufio.NewReaderSize(z, 1<<16)
	var h header
	line, err := r.ReadBytes('\n')
	if err != nil || json.Unmarshal(line, &h) != nil || h.Format != format {
		return
	}
	var entries []svn.LogEntry
	for {
		line, err := r.ReadBytes('\n')
		if err == io.EOF && len(line) == 0 {
			break
		}
		var e svn.LogEntry
		if err != nil || json.Unmarshal(line, &e) != nil {
			return // a cut-off or damaged file: fetch it again
		}
		entries = append(entries, e)
	}
	slices.SortFunc(entries, func(a, b svn.LogEntry) int { return b.Revision - a.Revision })
	l.entries, l.built = slices.CompactFunc(entries, func(a, b svn.LogEntry) bool { return a.Revision == b.Revision }), h.Built
}

// write replaces l's file with all of it. A file that can't be written only
// means the next session fetches the log again.
func (l *folderLog) write(key string) {
	uuid, path, _ := strings.Cut(key, "/")
	var b bytes.Buffer
	z, _ := gzip.NewWriterLevel(&b, gzip.BestSpeed)
	enc := json.NewEncoder(z)
	_ = enc.Encode(header{Format: format, UUID: uuid, Path: "/" + path, Built: l.built})
	for _, e := range l.entries {
		_ = enc.Encode(e)
	}
	if z.Close() != nil || os.MkdirAll(filepath.Dir(l.file), 0o700) != nil {
		return
	}
	tmp := l.file + ".tmp"
	if os.WriteFile(tmp, b.Bytes(), 0o600) != nil || os.Rename(tmp, l.file) != nil {
		_ = os.Remove(tmp)
	}
}

// append adds entries to l's file as one more gzip member.
func (l *folderLog) append(entries []svn.LogEntry) {
	var b bytes.Buffer
	z, _ := gzip.NewWriterLevel(&b, gzip.BestSpeed)
	enc := json.NewEncoder(z)
	for _, e := range entries {
		_ = enc.Encode(e)
	}
	if z.Close() != nil {
		return
	}
	f, err := os.OpenFile(l.file, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return
	}
	_, werr := f.Write(b.Bytes())
	if f.Close() != nil || werr != nil {
		_ = os.Remove(l.file) // half written: start again next time
	}
}

// safeName keeps a UUID usable as a folder name.
func safeName(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' {
			return r
		}
		return '_'
	}, s)
}
