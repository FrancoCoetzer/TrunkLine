"use strict";
// TrunkLine's page: TortoiseSVN's project settings.
// One of the page's scripts (index.html loads them in order); they share one
// global scope, so core.js's helpers and state are used here as they are.

// ---- Project settings ------------------------------------------------------------------------
//
// The bugtraq:* and tsvn:* properties a team sets on its folders (Go:
// app_project.go): issue numbers in log messages become links to the issue
// tracker, the commit box gets an issue field, a message template, a minimum
// length and a line-width marker, and the lock note a template and minimum.

state.project = null;

// loadProject reads the working copy's settings (quietly: a working copy
// without them, or an old svn, just has none) and applies them.
async function loadProject(path) {
  let p = null;
  try { p = await call("ProjectSettings", path); } catch { /* none */ }
  if (!state.view || state.view.path !== path) return;
  state.project = p;
  const m = $("commitMsg");
  $("issueRow").hidden = !(p && p.issueMessage);
  $("issueLabel").textContent = p ? p.issueLabel : "";
  $("issueId").inputMode = p && p.issueNumbers ? "numeric" : "text";
  m.classList.toggle("ruled", !!(p && p.widthMarker));
  m.wrap = p && p.widthMarker ? "off" : "soft"; // long lines run past the marker, as typed
  m.style.setProperty("--ruler", p && p.widthMarker ? p.widthMarker + "ch" : "0");
  m.title = p && p.widthMarker ? `This project keeps lines under ${p.widthMarker} characters (the line in the box)` : "";
  // The template, once per working copy opened (not again if it's cleared).
  if (!m.value && m.dataset.filled !== path) m.value = p ? p.commitTemplate : "";
  m.dataset.filled = path;
}

// commitTemplate is what the commit box starts from.
function commitTemplate() { return (state.project && state.project.commitTemplate) || ""; }

// issueRefs finds the issue numbers in a log message, as TortoiseSVN does:
// [{start, end, id}] in order. bugtraq:logregex is one regex whose groups are
// the numbers, or two (find the mention, then the numbers in it); without it,
// bugtraq:message's text around %BUGID%.
function issueRefs(text) {
  const p = state.project;
  if (!p || !text) return [];
  const refs = [];
  try {
    if (p.issueRegex.length === 2) {
      const inner = new RegExp(p.issueRegex[1], "gd");
      for (const m of text.matchAll(new RegExp(p.issueRegex[0], "g"))) {
        for (const n of m[0].matchAll(inner)) {
          const [s, e] = n.indices[1] || n.indices[0];
          if (e > s) refs.push({ start: m.index + s, end: m.index + e, id: m[0].slice(s, e) });
        }
      }
    } else if (p.issueRegex.length === 1) {
      for (const m of text.matchAll(new RegExp(p.issueRegex[0], "gd"))) {
        for (let g = 1; g < m.length; g++) {
          if (m.indices[g] && m.indices[g][1] > m.indices[g][0]) {
            const [s, e] = m.indices[g];
            refs.push({ start: s, end: e, id: text.slice(s, e) });
          }
        }
      }
    } else if (p.issueMessage.includes("%BUGID%")) {
      const esc = s => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
      const [before, after] = p.issueMessage.split("%BUGID%");
      const id = p.issueNumbers ? "\\d+" : "[^\\s,]+";
      const re = new RegExp(esc(before.trim()) + "\\s*(" + id + "(?:\\s*,\\s*" + id + ")*)" + esc(after.trim()), "gd");
      for (const m of text.matchAll(re)) {
        const [s0] = m.indices[1];
        for (const n of m[1].matchAll(new RegExp(id, "g"))) {
          refs.push({ start: s0 + n.index, end: s0 + n.index + n[0].length, id: n[0] });
        }
      }
    }
  } catch { return []; } // a regex this page can't read
  refs.sort((a, b) => a.start - b.start);
  return refs.filter((r, i) => i === 0 || r.start >= refs[i - 1].end);
}

// withIssueLinks is text as nodes, its issue numbers links to the tracker
// (when the project has one).
function withIssueLinks(text) {
  const p = state.project;
  if (!p || !p.issueUrl) return [text];
  const out = [];
  let at = 0;
  for (const r of issueRefs(text)) {
    out.push(text.slice(at, r.start));
    const wc = state.view.path;
    out.push(el("a", { href: "#", class: "issue", title: "Open issue " + r.id + " in the issue tracker",
      onclick: ev => { ev.preventDefault(); ev.stopPropagation(); call("OpenIssue", wc, r.id).catch(report); } }, text.slice(r.start, r.end)));
    at = r.end;
  }
  out.push(text.slice(at));
  return out;
}

// withIssue adds the issue field's line to a commit message (bugtraq:message):
// the message, or null after telling why it can't be committed.
async function withIssue(msg) {
  const p = state.project;
  if (!p || !p.issueMessage) return msg;
  const ids = $("issueId").value.trim().replace(/\s*,\s*/g, ",");
  if (!ids) {
    if (p.issueWarn && !await confirmDanger("No issue number",
      "This project asks for an issue number with each commit (" + p.issueLabel.replace(/:$/, "") + ").", "Commit without one")) return null;
    return msg;
  }
  if (p.issueNumbers && !/^\d+(,\d+)*$/.test(ids)) {
    $("issueId").focus();
    toast("The issue field takes numbers only (several: 12, 34).");
    return null;
  }
  const line = p.issueMessage.replaceAll("%BUGID%", ids);
  return p.issueAppend ? msg.replace(/\s+$/, "") + "\n" + line : line + "\n" + msg;
}
