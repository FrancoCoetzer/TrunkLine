"use strict";
// TrunkLine's page: a working copy.
// One of the page's scripts (index.html loads them in order); they share one
// global scope, so core.js's helpers and state are used here as they are.

// ---- A working copy ------------------------------------------------------------------

async function openWc(path) {
  if (!(state.view && state.view.type === "wc" && state.view.path === path)) {
    state.checked = new Set();
    state.known = new Set();
    state.diffPath = null;
    state.log = [];
    state.logRev = null;
    state.incoming = false;
    state.incomingN = null;
    state.info = null;
    state.changes = [];
    state.shownPaths = null;
    clearBanner();
    setIncoming(0);
    state.incomingN = null; // not asked yet
    setTimeout(checkIncoming, 1500);
    state.locks = [];
    state.lockChecked = new Set();
    state.branches = null;
    $("commitMsg").value = "";
    $("commitMsg").dataset.filled = "";
    $("issueId").value = "";
    state.project = null;
    $("diff").replaceChildren();
    $("diffTitle").textContent = "Pick a file to see its changes";
    $("openFileBtn").hidden = true;
    $("blameFileBtn").hidden = true;
    $("historyFileBtn").hidden = true;
    $("fileMenuBtn").hidden = true;
    $("mergeFileBtn").hidden = true;
    state.historyFile = null;
    state.logSearch = "";
    $("logSearch").value = "";
    // Nothing of the previous working copy may show while this one loads.
    $("changes").replaceChildren(el("tr", {}, el("td", { class: "placeholder", colspan: 4 }, "Loading…")));
    $("changeCount").textContent = "";
    for (const id of ["log", "branches", "locks", "revDiff"]) $(id).replaceChildren();
    $("revDetail").hidden = true;
  }
  state.view = { type: "wc", path };
  store("last", JSON.stringify(state.view));
  const wc = state.wcs.find(w => w.path === path);
  $("wcName").textContent = wc ? wc.name : path;
  $("wcName").title = path;
  renderWcStatus();
  renderSidebar();
  showView("wc");
  setTab(currentTab());
  await refreshWc(false);
}

async function refreshWc(remote) {
  const path = state.view.path;
  loadProject(path); // js/project.js; the settings can change with an update
  try {
    const [info, st] = await Promise.all([call("Info", path), call("Status", path, remote)]);
    if (!state.view || state.view.path !== path) return;
    state.info = info;
    // The URL only when the branch chip can't say where this is (a layout without trunk/branches/tags).
    $("wcUrl").textContent = readable(info.relativeUrl || info.url);
    $("wcUrl").title = info.url;
    $("wcUrl").hidden = !!branchOf(info.relativeUrl || "");
    showBranchChip(info.relativeUrl || "");
    $("wcBranch").title += "\n" + info.url;
    state.changes = st.changes;
    if (remote) {
      state.incoming = true;
      setIncoming(st.changes.filter(c => c.repoItem).length);
    }
    renderChanges();
    updateRenameHint();
    if (currentTab() === "history" && !state.log.length) loadLog(true);
  } catch (e) {
    report(e);
  }
}

function stInfo(ch) {
  const items = {
    modified: "M", added: "A", deleted: "D", replaced: "R", unversioned: "?", missing: "!",
    conflicted: "C", obstructed: "~", external: "X", incomplete: "!", ignored: "I",
  };
  if (ch.treeConflict) return { letter: "C", cls: "conflicted", label: "tree conflict" };
  if (ch.props === "conflicted") return { letter: "C", cls: "conflicted", label: "property conflict" };
  if (items[ch.item]) return { letter: items[ch.item], cls: ch.item, label: ch.item };
  if (ch.props === "modified") return { letter: "P", cls: "props", label: "properties modified" };
  if (ch.locked) return { letter: "L", cls: "missing", label: "locked: run Cleanup" };
  return { letter: "", cls: "", label: "" };
}

// localChange says whether the row has something to commit or revert (not
// just an incoming change from the server).
function localChange(ch) {
  return ch.item !== "normal" && ch.item !== "external" && ch.item !== "none" || ch.props === "modified" || ch.props === "conflicted" || ch.treeConflict;
}

function isConflict(c) {
  return c.item === "conflicted" || c.props === "conflicted" || c.treeConflict;
}

const plural = (n, one, many = one + "s") => `${n.toLocaleString()} ${n === 1 ? one : many}`;

// renderWcStatus is the line next to the working copy's name: where it
// stands in svn's usual cycle (update, change, commit) and what comes next.
// Conflicts first (nothing can be committed until they're resolved), then
// changes on the server (update before committing), then your own changes.
function renderWcStatus() {
  const s = $("wcStatus");
  if (!state.info) { s.textContent = ""; s.className = "wcstatus"; return; }
  const ch = state.changes || [];
  const conflicts = ch.filter(isConflict).length;
  const local = ch.filter(c => localChange(c) && c.item !== "unversioned" && !isConflict(c)).length;
  const fresh = ch.filter(c => c.item === "unversioned").length;
  const n = state.incomingN;
  const at = `r${state.info.revision}`;
  let text, cls;
  if (conflicts) {
    text = `${plural(conflicts, "conflict")}: resolve ${conflicts === 1 ? "it" : "them"} before you commit`;
    cls = "err";
  } else if (n) {
    text = `${plural(n, "file")} changed on the server: ${local ? "update before you commit" : "update to get them"}`;
    cls = "warn";
  } else if (local || fresh) {
    text = [local && plural(local, "change") + " to commit", fresh && plural(fresh, "new file")].filter(Boolean).join(", ");
    cls = "local";
  } else {
    text = n === 0 ? "Up to date" : "No changes";
    cls = n === 0 ? "ok" : "";
  }
  s.textContent = `${text} · ${at}`;
  s.title = s.textContent + "\n" + `Your working copy was last updated to revision ${state.info.revision}` +
    (n === null ? "" : n ? `; the server has newer changes to ${plural(n, "file")}` : "; the server has nothing newer");
  s.className = "wcstatus " + cls;
}

function visibleChanges() {
  const showUnv = $("showUnversioned").checked;
  return state.changes.filter(c => showUnv || c.item !== "unversioned");
}

function renderChanges() {
  const hadFocus = $("changes").contains(document.activeElement);
  const rows = visibleChanges();
  // Rows that weren't listed last time get a brief highlight (not on the first listing).
  const before = state.shownPaths;
  state.shownPaths = new Set(rows.map(c => c.path));
  for (const c of state.changes) {
    if (!state.known.has(c.path)) {
      state.known.add(c.path);
      if (localChange(c) && c.item !== "unversioned") state.checked.add(c.path);
    }
  }
  const paths = new Set(state.changes.map(c => c.path));
  for (const p of state.checked) if (!paths.has(p)) state.checked.delete(p);

  const tb = $("changes");
  // The buttons that live in group headings go back to their shelf before the rows are made again.
  $("parked").append($("resolveBox"), $("addBtn"), $("ignoreBtn"));
  tb.replaceChildren();
  // New rows flash briefly: a few new files stand out; thousands (a big
  // refactor, a first listing) would only be noise, and slow.
  const flash = before && rows.filter(c => !before.has(c.path)).length <= MAX_FLASH ? before : null;

  // The groups, in the order svn's work goes: conflicts to resolve; your
  // changes (by changelist) to commit; new files to add or ignore; and what
  // changed on the server, which an update brings.
  const conflicts = state.changes.filter(isConflict);
  const mine = state.changes.filter(c => localChange(c) && c.item !== "unversioned" && !isConflict(c));
  const fresh = state.changes.filter(c => c.item === "unversioned");
  const remote = state.changes.filter(c => !localChange(c));
  const lists = [...new Set(mine.map(c => c.changelist).filter(Boolean))].sort((a, b) => a.localeCompare(b));
  const items = [];
  const group = (members, head) => {
    if (!members.length) return;
    items.push(() => groupRow(members, head));
    for (const ch of members) items.push(() => changeRow(ch, flash, true));
  };
  group(conflicts, { key: "conflicts", cls: "conflicts", title: "Conflicts",
    hint: "Fix each one (Merge… helps), then mark it resolved", extras: [$("resolveBox")] });
  if (mine.length) {
    group(mine.filter(c => !c.changelist), { key: "changes", title: lists.length ? "Not in a changelist" : "Changes",
      hint: lists.length ? "" : "Ticked ones go in the commit" });
    for (const n of lists) group(mine.filter(c => c.changelist === n), { key: "changelist:" + n, changelist: n });
  }
  if (fresh.length && $("showUnversioned").checked) {
    group(fresh, { key: "new", title: "New files", hint: "Not in svn yet",
      extras: [$("addBtn"), $("ignoreBtn"), hideNewButton("Hide")] });
  } else if (fresh.length) {
    items.push(() => groupRow([], { key: "new", title: "New files", count: fresh.length, hint: "hidden", extras: [hideNewButton("Show")] }));
  }
  group(remote, { key: "remote", title: "On the server", hint: "Changed since your last update: Update brings them", tick: false });
  if (!items.length) tb.append(el("tr", {}, el("td", { colspan: 4, class: "placeholder" }, "No local changes")));
  appendRows(tb, items, 0, hadFocus);
  afterChanges();
}

function hideNewButton(label) {
  return el("button", { type: "button", class: "ghost", title: "Show or hide files svn doesn't know yet (View menu)",
    onclick: e => { e.stopPropagation(); $("showUnversioned").click(); } }, label);
}

const MAX_FLASH = 50;    // more new rows than this: none flash
const ROWS_CHUNK = 500;  // rows drawn at a time; more as the list is scrolled

// appendRows draws items (functions making rows) from from on, ROWS_CHUNK at
// a time: a row at the end draws the next ones when it scrolls near view.
// Ticking, All and the buttons work on state, so rows not drawn yet count.
// all: draw every one (Show all).
function appendRows(tb, items, from, refocus, all = false) {
  const to = all ? items.length : Math.min(items.length, from + ROWS_CHUNK);
  const frag = document.createDocumentFragment();
  for (let i = from; i < to; i++) frag.append(items[i]());
  tb.append(frag);
  if (to < items.length) {
    const more = el("tr", { class: "more" }, el("td", { colspan: 4, class: "placeholder" },
      `${(items.length - to).toLocaleString()} more… `,
      el("button", { type: "button", class: "ghost", onclick: e => {
        e.stopPropagation();
        io.disconnect();
        more.remove();
        appendRows(tb, items, to, false, true);
      } }, "Show all")));
    tb.append(more);
    const io = new IntersectionObserver(es => {
      if (!es.some(e => e.isIntersecting)) return;
      io.disconnect();
      if (!more.isConnected) return; // the list was drawn again since
      more.remove();
      appendRows(tb, items, to, false);
    }, { root: tb.closest(".scroll"), rootMargin: "600px 0px" });
    io.observe(more);
  }
  rovingRows(tb, refocus);
}

// groupRow is a heading in the Changes list: its title, a box that ticks the
// whole group, a hint saying what the group is for, and its buttons.
// head: {key, title, hint, cls, extras, tick, count, changelist}.
function groupRow(members, head) {
  const can = members.filter(localChange);
  const name = head.changelist;
  const tick = head.tick !== false && can.length > 0;
  const box = tick ? el("input", { type: "checkbox", "aria-label": "Include every file in " + (name ? "changelist " + name : head.title) }) : null;
  const sync = () => {
    if (!box) return;
    box.checked = can.every(c => state.checked.has(c.path));
    box.indeterminate = !box.checked && can.some(c => state.checked.has(c.path));
  };
  sync();
  if (box) {
    box.onclick = e => {
      e.stopPropagation();
      for (const c of can) if (box.checked) state.checked.add(c.path); else state.checked.delete(c.path);
      renderChanges();
    };
  }
  const n = head.count ?? members.length;
  const extras = [...(head.extras || [])];
  if (name) {
    extras.push(el("button", {
      type: "button", class: "ghost", title: "Take every file out of this changelist (the changes stay)",
      onclick: e => { e.stopPropagation(); setChangelist(members, ""); },
    }, "Ungroup"));
  }
  const tr = el("tr", { class: "group " + (head.cls || "") },
    el("td", {}, box || ""),
    el("td", { colspan: 3 }, el("div", { class: "sechead" },
      name ? el("span", { class: "clname", title: "A changelist: commit it on its own by ticking only it" }, name) : el("span", { class: "sectitle" }, head.title),
      el("span", { class: "muted" }, String(n)),
      head.hint ? el("span", { class: "hint" }, head.hint) : null,
      extras.length ? el("span", { class: "secbtns" }, ...extras) : null)));
  tr._sync = sync;
  tr.dataset.key = "group:" + head.key;
  if (box) tr._space = () => box.click();
  return tr;
}

function changeRow(ch, before, grouped) {
  const si = stInfo(ch);
  const can = localChange(ch);
  const box = el("input", { type: "checkbox", disabled: !can, hidden: !can, "aria-label": "Include " + ch.path });
  box.checked = can && state.checked.has(ch.path);
  box.onclick = e => {
    e.stopPropagation();
    if (box.checked) state.checked.add(ch.path); else state.checked.delete(ch.path);
    updateChangeButtons();
  };
  const fresh = before && !before.has(ch.path) ? " fresh" : "";
  const tr = el("tr", { class: (ch.path === state.diffPath ? "sel" : "") + fresh + (grouped && ch.changelist ? " ingroup" : ""), onclick: () => showDiff(ch) },
    el("td", {}, box),
    el("td", {}, el("span", { class: "st st-" + si.cls, title: si.label, "aria-hidden": "true" }, si.letter),
      el("span", { class: "sr-only" }, si.label)),
    el("td", {}, ch.repoItem ? el("span", { class: "incoming", title: "changed on the server: " + ch.repoItem }, "*") : ""),
    el("td", { class: "path", title: ch.path + (ch.changelist ? "  (changelist " + ch.changelist + ")" : "") },
      ch.path + (ch.isDir ? "/" : ""), lockMark(ch.lockState, ch.lock)));
  tr.ondblclick = () => Go().Open(state.view.path, ch.path);
  tr.oncontextmenu = e => { e.preventDefault(); showDiff(ch); openMenuAt($("fileMenu"), e, tr); };
  tr.dataset.key = ch.path;
  tr._move = () => showDiff(ch);
  if (can) tr._space = () => box.click();
  tr._enter = () => Go().Open(state.view.path, ch.path);
  return tr;
}

function afterChanges() {
  // The file whose diff is shown has gone from the list (committed, reverted, ignored): clear the diff.
  if (state.diffPath && !state.changes.some(c => c.path === state.diffPath)) {
    state.diffPath = null;
    $("diff").replaceChildren();
    $("diffTitle").textContent = "Pick a file to see its changes";
    for (const id of ["openFileBtn", "blameFileBtn", "historyFileBtn", "propsFileBtn", "moveFileBtn", "mergeFileBtn", "fileMenuBtn"]) $(id).hidden = true;
  }
  // The banner's guidance is done with once there's nothing left to act on.
  if (state.banner && state.banner.kind === "conflict" && !state.changes.some(c => c.item === "conflicted" || c.props === "conflicted" || c.treeConflict)) clearBanner();
  if (state.banner && !state.changes.some(c => localChange(c) && c.item !== "unversioned")) clearBanner();
  const local = state.changes.filter(localChange).length;
  $("changeCount").textContent = `${checkedChanges().length.toLocaleString()} of ${local.toLocaleString()} ticked`;
  updateChangeButtons();
  renderWcStatus();
}

// newFiles: what the New files group's Add and Ignore act on: the ticked
// new files, or all of them when none is ticked.
function newFiles() {
  const fresh = state.changes.filter(c => c.item === "unversioned");
  const ticked = fresh.filter(c => state.checked.has(c.path));
  return ticked.length ? ticked : fresh;
}

function checkedChanges() {
  return state.changes.filter(c => state.checked.has(c.path) && localChange(c));
}

function updateChangeButtons() {
  const sel = checkedChanges();
  const rows = visibleChanges().filter(localChange);
  $("selAll").checked = rows.length > 0 && rows.every(c => state.checked.has(c.path));
  for (const tr of $("changes").querySelectorAll(":scope > tr.group")) tr._sync();
  const blocked = sel.some(isConflict);
  $("commitBtn").disabled = !sel.length || blocked;
  $("changeCount").textContent = `${sel.length.toLocaleString()} of ${state.changes.filter(localChange).length.toLocaleString()} ticked`;
  $("commitBtn").replaceChildren(icon("arrow-up-from-line"), sel.length ? "Commit " + plural(sel.length, "change") : "Commit");
  const b = branchOf(state.info ? state.info.relativeUrl || "" : "");
  $("commitTo").textContent = blocked ? "Resolve the conflicts first" : sel.length && b ? (b.kind === "trunk" ? "to trunk" : `to ${b.kind} ${b.name}`) : sel.length ? "" : "Tick the changes to commit";
  $("revertBtn").disabled = !sel.some(c => c.item !== "unversioned");
  const fresh = newFiles();
  const tickedNew = fresh.filter(c => state.checked.has(c.path)).length;
  $("addBtn").textContent = tickedNew ? "Add " + tickedNew : "Add all";
  $("addBtn").disabled = !fresh.length;
  $("ignoreBtn").disabled = !fresh.length;
  $("changelistBtn").disabled = !sel.some(canChangelist);
  $("resolveBox").hidden = !state.changes.some(isConflict);
  $("keepLocksBox").hidden = !sel.some(c => c.lockState === "mine");
}

$("selAll").onchange = () => {
  for (const c of visibleChanges().filter(localChange)) {
    if ($("selAll").checked) state.checked.add(c.path); else state.checked.delete(c.path);
  }
  renderChanges();
};
$("showUnversioned").onchange = () => {
  store("showUnversioned", $("showUnversioned").checked ? "1" : "0");
  renderChanges();
};
