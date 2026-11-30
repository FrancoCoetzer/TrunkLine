package svn

// What svn log --search matches, for searching a saved log (internal/logcache)
// the way svn would: the same pattern (searchGlob), compared the same way.
//
// svn compares a pattern with the author, the date (as svn:date has it), the
// message and each changed path and the path it was copied from (with -v),
// anywhere in it (svn wraps the pattern in *...*), after folding both: decomposed, case-folded (ß is ss) and without accents
// (svn_utf__xfrm), then apr_fnmatch with no flags (* also matches / and
// newlines; [!a] and [^a] are both "not a"; \ escapes).

import (
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// svnDate is how svn writes svn:date.
const svnDate = "2006-01-02T15:04:05.000000Z"

// LogMatcher is one search (see LogSearch). Not for use by two goroutines
// at once.
type LogMatcher struct {
	pat []rune
	buf []rune // the folded field being matched
}

// NewLogMatcher is the matcher for search as LogSearch reads it; nil when
// search matches everything (empty, or only stars).
func NewLogMatcher(search string) *LogMatcher {
	if strings.Trim(search, "* ") == "" {
		return nil
	}
	// svn looks for the pattern anywhere in a field: "*pattern*".
	return &LogMatcher{pat: []rune(foldText("*" + searchGlob(search) + "*"))}
}

// Match tells whether svn log --search would keep e.
func (m *LogMatcher) Match(e LogEntry) bool {
	if m == nil {
		return true
	}
	if e.Author != "" && m.matches(e.Author) {
		return true
	}
	if !e.Date.IsZero() && m.matches(e.Date.UTC().Format(svnDate)) {
		return true
	}
	if m.matches(e.Message) {
		return true
	}
	for _, p := range e.Paths {
		if m.matches(p.Path) || (p.CopyFrom != "" && m.matches(p.CopyFrom)) {
			return true
		}
	}
	return false
}

func (m *LogMatcher) matches(s string) bool {
	m.buf = m.buf[:0]
	if ascii(s) { // folded, plain ASCII is only lower-cased
		for i := 0; i < len(s); i++ {
			c := s[i]
			if 'A' <= c && c <= 'Z' {
				c += 'a' - 'A'
			}
			m.buf = append(m.buf, rune(c))
		}
	} else {
		for _, r := range foldText(s) {
			m.buf = append(m.buf, r)
		}
	}
	return fnmatch(m.pat, m.buf)
}

func ascii(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

var folder = cases.Fold()

// foldText is svn_utf__xfrm's case- and accent-insensitive form of s.
func foldText(s string) string {
	s = norm.NFD.String(folder.String(norm.NFD.String(s)))
	return strings.Map(func(r rune) rune {
		if unicode.In(r, unicode.Mn, unicode.Mc, unicode.Me) {
			return -1
		}
		return r
	}, s)
}

// fnmatch is apr_fnmatch(pattern, s, 0): the whole of s against pattern.
func fnmatch(p, s []rune) bool {
	// The usual backtracking: on a mismatch, go back to the last * and let it
	// take one more character.
	pi, si := 0, 0
	starP, starS := -1, 0
	for si < len(s) {
		if pi < len(p) {
			switch p[pi] {
			case '*':
				for pi < len(p) && p[pi] == '*' {
					pi++
				}
				if pi == len(p) {
					return true
				}
				starP, starS = pi, si
				continue
			case '?':
				pi++
				si++
				continue
			case '[':
				if ok, n, valid := matchClass(p[pi:], s[si]); valid {
					if ok {
						pi += n
						si++
						continue
					}
					break
				}
				if s[si] == '[' { // no closing ]: a plain [
					pi++
					si++
					continue
				}
			case '\\':
				if pi+1 < len(p) {
					if p[pi+1] == s[si] {
						pi += 2
						si++
						continue
					}
					break
				}
				if s[si] == '\\' {
					pi++
					si++
					continue
				}
			default:
				if p[pi] == s[si] {
					pi++
					si++
					continue
				}
			}
		}
		if starP < 0 {
			return false
		}
		starS++
		pi, si = starP, starS
	}
	for pi < len(p) && p[pi] == '*' {
		pi++
	}
	return pi == len(p)
}

// matchClass matches c against the [...] at the start of p: whether it
// matched, the class's length, and whether p starts a class at all (one with
// a closing ]).
func matchClass(p []rune, c rune) (ok bool, n int, valid bool) {
	i := 1
	neg := false
	if i < len(p) && (p[i] == '!' || p[i] == '^') {
		neg = true
		i++
	}
	first := true
	for i < len(p) {
		if p[i] == ']' && !first {
			return ok != neg, i + 1, true
		}
		first = false
		lo := p[i]
		if lo == '\\' && i+1 < len(p) {
			i++
			lo = p[i]
		}
		i++
		hi := lo
		if i+1 < len(p) && p[i] == '-' && p[i+1] != ']' {
			hi = p[i+1]
			if hi == '\\' && i+2 < len(p) {
				i++
				hi = p[i+1]
			}
			i += 2
		}
		if lo <= c && c <= hi {
			ok = true
		}
	}
	return false, 0, false
}
