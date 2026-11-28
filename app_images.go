package main

// Images for the image diffs. The page asks for /tl-image?... and gets the
// picture's bytes from the AssetServer's Handler: no base64 through the
// bridge. Two kinds of request:
//
//	/tl-image?wc=<working copy>&rel=<path in it>&side=work   the file on disk
//	/tl-image?wc=<working copy>&rel=<path in it>&side=base   its BASE (svn cat -r BASE)
//	/tl-image?url=<repository URL>&path=<path under it>&rev=<n>   a file at a revision (0: the latest)
//
// Only working copies in the list are served from, and only paths inside them.

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"trunkline/internal/config"
)

// maxImage is the biggest picture the image diffs fetch.
const maxImage = 256 << 20

// imageTypes are the formats the image diffs show, by extension.
var imageTypes = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif",
	".webp": "image/webp", ".svg": "image/svg+xml", ".bmp": "image/bmp", ".ico": "image/x-icon",
}

// imageServer answers the page's /tl-image requests (main.go puts it in the AssetServer).
type imageServer struct{ a *App }

func (s imageServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/tl-image" || r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}
	q := r.URL.Query()
	name := q.Get("rel")
	if q.Get("url") != "" {
		name = q.Get("path")
		if name == "" {
			name = q.Get("url")
		}
	}
	ctype, ok := imageTypes[strings.ToLower(filepath.Ext(name))]
	if !ok {
		http.Error(w, "not a picture TrunkLine shows", http.StatusBadRequest)
		return
	}
	b, status, err := s.read(q)
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("Content-Length", strconv.Itoa(len(b)))
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:") // an SVG's scripts never run
	_, _ = w.Write(b)
}

// read gets the picture a request names, or an HTTP status and why not.
func (s imageServer) read(q url.Values) ([]byte, int, error) {
	a := s.a
	c, err := a.client()
	if err != nil {
		return nil, http.StatusServiceUnavailable, err
	}
	if u := q.Get("url"); u != "" {
		rev, _ := strconv.Atoi(q.Get("rev"))
		if p := q.Get("path"); p != "" {
			u = strings.TrimRight(u, "/") + "/" + escapeURLPath(p)
		}
		host := hostOf(u)
		b, err := c.CatURL(a.ctx, a.opts(host), u, rev)
		if err != nil {
			return nil, http.StatusBadGateway, a.wrap(err, host)
		}
		return b, 0, nil
	}
	wc, rel := q.Get("wc"), q.Get("rel")
	if !a.knownWorkingCopy(wc) {
		return nil, http.StatusForbidden, errNotListed
	}
	path := filepath.Join(wc, filepath.FromSlash(rel))
	if r, err := filepath.Rel(wc, path); err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return nil, http.StatusForbidden, errNotListed
	}
	switch q.Get("side") {
	case "work":
		st, err := os.Stat(path)
		switch {
		case err != nil:
			return nil, http.StatusNotFound, err
		case st.Size() > maxImage:
			return nil, http.StatusRequestEntityTooLarge, errTooBig
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, http.StatusInternalServerError, err
		}
		return b, 0, nil
	case "base":
		host := a.wcHost(wc)
		b, err := c.Cat(a.ctx, a.opts(host), path)
		if err != nil {
			return nil, http.StatusNotFound, a.wrap(err, host)
		}
		return b, 0, nil
	}
	return nil, http.StatusBadRequest, errBadSide
}

type imageError string

func (e imageError) Error() string { return string(e) }

const (
	errNotListed = imageError("not a file in one of your working copies")
	errTooBig    = imageError("too big to show (over 256 MB)")
	errBadSide   = imageError("side must be work or base")
)

// knownWorkingCopy tells whether wc is in the list of working copies.
func (a *App) knownWorkingCopy(wc string) bool {
	known := false
	a.cfg.Read(func(c *config.Config) {
		for _, w := range c.WorkingCopies {
			if wc != "" && filepath.Clean(w.Path) == filepath.Clean(wc) {
				known = true
			}
		}
	})
	return known
}

// escapeURLPath escapes each segment of a path for use under a URL.
func escapeURLPath(p string) string {
	segs := strings.Split(p, "/")
	for i, s := range segs {
		segs[i] = url.PathEscape(s)
	}
	return strings.Join(segs, "/")
}
