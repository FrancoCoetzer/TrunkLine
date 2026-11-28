package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestImageServer(t *testing.T) {
	a, wc := testApp(t)
	info, err := a.AddWorkingCopy(wc) // only working copies in the list are served from
	if err != nil {
		t.Fatal(err)
	}
	wc = info.Path
	old, changed := []byte("\x89PNG\r\n\x1a\nold"), []byte("\x89PNG\r\n\x1a\nchanged")
	pic := filepath.Join(wc, "img", "pic.png")
	if err := os.MkdirAll(filepath.Dir(pic), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pic, old, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "-q", "--parents", pic}, {"commit", "-q", "-m", "a picture", wc}} {
		if out, err := exec.Command("svn", args...).CombinedOutput(); err != nil {
			t.Fatalf("svn %v: %v\n%s", args, err, out)
		}
	}
	if err := os.WriteFile(pic, changed, 0o644); err != nil {
		t.Fatal(err)
	}

	get := func(v url.Values) (int, string, []byte) {
		rr := httptest.NewRecorder()
		imageServer{a}.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/tl-image?"+v.Encode(), nil))
		return rr.Code, rr.Header().Get("Content-Type"), rr.Body.Bytes()
	}
	wcQuery := func(rel, side string) url.Values { return url.Values{"wc": {wc}, "rel": {rel}, "side": {side}} }

	for _, c := range []struct {
		name string
		q    url.Values
		code int
		body []byte
	}{
		{"the file on disk", wcQuery("img/pic.png", "work"), 200, changed},
		{"its BASE", wcQuery("img/pic.png", "base"), 200, old},
		{"a URL at revision 1", url.Values{"url": {info.RepoRoot}, "path": {"img/pic.png"}, "rev": {"1"}}, 200, old},
		{"a URL, latest", url.Values{"url": {info.RepoRoot + "/img/pic.png"}}, 200, old},
		{"a working copy not in the list", url.Values{"wc": {t.TempDir()}, "rel": {"img/pic.png"}, "side": {"work"}}, 403, nil},
		{"a path out of the working copy", wcQuery("../outside.png", "work"), 403, nil},
		{"not a picture", wcQuery("img/notes.txt", "work"), 400, nil},
		{"no such side", wcQuery("img/pic.png", "theirs"), 400, nil},
		{"a missing file", wcQuery("img/none.png", "work"), 404, nil},
	} {
		code, ctype, body := get(c.q)
		if code != c.code {
			t.Errorf("%s: status %d, want %d (%s)", c.name, code, c.code, body)
			continue
		}
		if c.body != nil && (!bytes.Equal(body, c.body) || ctype != "image/png") {
			t.Errorf("%s: got %q (%s), want %q", c.name, body, ctype, c.body)
		}
	}
	rr := httptest.NewRecorder()
	imageServer{a}.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/elsewhere", nil))
	if rr.Code != 404 {
		t.Errorf("another path: %d", rr.Code)
	}
}
