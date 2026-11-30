package main

// TortoiseSVN's project settings: properties a team sets on its folders so
// every client behaves the same. TrunkLine reads the ones below from the
// working copy's top folder (and the folders above it in the repository)
// and ignores the rest.
//
//	bugtraq:url        the issue tracker's page for an issue, %BUGID% for its number
//	bugtraq:logregex   how to find issue numbers in log messages: one regex whose
//	                   groups are the numbers, or two lines (find the mention,
//	                   then the numbers in it)
//	bugtraq:message    the line added to a commit message, %BUGID% for the
//	                   numbers (also how they're found if there's no logregex)
//	bugtraq:label      the commit box's issue field label
//	bugtraq:number     only digits in the issue field (default yes)
//	bugtraq:append     the line goes after the message, not before (default yes)
//	bugtraq:warnifnoissue  ask before committing without an issue number
//	tsvn:logtemplate, tsvn:logtemplatecommit  a commit message to start from
//	tsvn:logtemplatelock  a lock note to start from
//	tsvn:logminsize    the shortest commit message allowed
//	tsvn:lockmsgminsize  the shortest lock note allowed
//	tsvn:logwidthmarker  a line at this column in the commit box

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ProjectSettings is what the page does with those properties.
type ProjectSettings struct {
	IssueURL     string   `json:"issueUrl"`     // with %BUGID%; "" when there's none (or it isn't http(s))
	IssueRegex   []string `json:"issueRegex"`   // one or two regular expressions
	IssueMessage string   `json:"issueMessage"` // with %BUGID%
	IssueLabel   string   `json:"issueLabel"`
	IssueNumbers bool     `json:"issueNumbers"`
	IssueAppend  bool     `json:"issueAppend"`
	IssueWarn    bool     `json:"issueWarn"`

	CommitTemplate string `json:"commitTemplate"`
	LockTemplate   string `json:"lockTemplate"`
	LogMinSize     int    `json:"logMinSize"`
	LockMinSize    int    `json:"lockMinSize"`
	WidthMarker    int    `json:"widthMarker"`
}

// ProjectSettings reads a working copy's project settings.
func (a *App) ProjectSettings(wc string) (*ProjectSettings, error) {
	c, err := a.client()
	if err != nil {
		return nil, err
	}
	host := a.wcHost(wc)
	props, err := c.ProjectProps(a.ctx, a.opts(host), wc)
	if err != nil {
		return nil, a.wrap(err, host)
	}
	info, err := c.Info(a.ctx, a.opts(host), wc)
	if err != nil {
		return nil, a.wrap(err, host)
	}
	return projectSettings(props, info.RepoRoot), nil
}

func projectSettings(p map[string]string, repoRoot string) *ProjectSettings {
	yes := func(name string, def bool) bool {
		v, ok := p[name]
		if !ok {
			return def
		}
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "true", "yes":
			return true
		case "false", "no":
			return false
		}
		return def
	}
	num := func(name string) int {
		n, _ := strconv.Atoi(strings.TrimSpace(p[name]))
		return max(n, 0)
	}
	template := func(names ...string) string {
		for _, n := range names {
			if v, ok := p[n]; ok {
				return v
			}
		}
		return ""
	}
	s := &ProjectSettings{
		IssueURL:     issueURL(strings.TrimSpace(p["bugtraq:url"]), repoRoot),
		IssueRegex:   []string{},
		IssueMessage: strings.TrimRight(p["bugtraq:message"], "\n"),
		IssueLabel:   strings.TrimSpace(p["bugtraq:label"]),
		IssueNumbers: yes("bugtraq:number", true),
		IssueAppend:  yes("bugtraq:append", true),
		IssueWarn:    yes("bugtraq:warnifnoissue", false),

		CommitTemplate: template("tsvn:logtemplatecommit", "tsvn:logtemplate"),
		LockTemplate:   template("tsvn:logtemplatelock"),
		LogMinSize:     num("tsvn:logminsize"),
		LockMinSize:    num("tsvn:lockmsgminsize"),
		WidthMarker:    num("tsvn:logwidthmarker"),
	}
	for _, l := range strings.Split(p["bugtraq:logregex"], "\n") {
		if l = strings.TrimSpace(l); l != "" && len(s.IssueRegex) < 2 {
			s.IssueRegex = append(s.IssueRegex, l)
		}
	}
	if s.IssueLabel == "" {
		s.IssueLabel = "Bug-ID / Issue-Nr:"
	}
	return s
}

// issueURL makes bugtraq:url absolute: "^/..." is from the repository root,
// "/..." from its server. Only http and https pages are opened.
func issueURL(u, repoRoot string) string {
	switch {
	case strings.HasPrefix(u, "^/"):
		u = strings.TrimRight(repoRoot, "/") + u[1:]
	case strings.HasPrefix(u, "/"):
		if r, err := url.Parse(repoRoot); err == nil {
			u = r.Scheme + "://" + r.Host + u
		}
	}
	if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") || !strings.Contains(u, "%BUGID%") {
		return ""
	}
	return u
}

// OpenIssue opens an issue's page from the working copy's bugtraq:url, in
// the browser. Only that page: the page sends the issue number, not a URL.
func (a *App) OpenIssue(wc, id string) error {
	s, err := a.ProjectSettings(wc)
	if err != nil {
		return err
	}
	if s.IssueURL == "" || id == "" {
		return &appError{Kind: "other", Message: "This working copy has no issue tracker link (bugtraq:url)."}
	}
	u := strings.ReplaceAll(s.IssueURL, "%BUGID%", url.PathEscape(id))
	if !a.noEvents {
		runtime.BrowserOpenURL(a.ctx, u)
	}
	a.lastOpened = u
	return nil
}
