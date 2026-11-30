"use strict";
// TrunkLine's page: the right-click menus (also on each item's ⋯ button).
// One of the page's scripts (index.html loads them in order); they share one
// global scope, so core.js's helpers and state are used here as they are.
//
// Where actions live: the next step of svn's cycle (Update, Commit) is a
// button where you look; what you do to one thing (a file, a working copy, a
// repository) is in that thing's menu; anything that throws work away or
// removes something is red, asks first, and comes last in its menu.

// ---- A working copy or a repository in the sidebar ------------------------------------

Object.assign(commands, {
  wcItemOpen: () => state.menuWc && openWc(state.menuWc.path),
  wcItemFolder: () => state.menuWc && Go().Open(state.menuWc.path, ""),
  wcItemCopy: () => state.menuWc && copyText(state.menuWc.path),
  serverItemOpen: () => state.menuServer && openBrowse(state.menuServer.url, state.menuServer.url, state.menuServer.name),
  serverItemCopy: () => state.menuServer && copyText(state.menuServer.url),
});

$("removeWcBtn").onclick = async () => {
  const wc = state.menuWc;
  if (!wc) return;
  if (!await confirmDanger("Remove from the list?", `${wc.name} (${wc.path}) leaves the sidebar. The files stay on disk.`, "Remove")) return;
  await Go().RemoveWorkingCopy(wc.path);
  if (state.view && state.view.type === "wc" && state.view.path === wc.path) {
    state.view = null;
    store("last", "");
    showView("welcome");
  }
  await reloadLists();
};

$("removeServerBtn").onclick = async () => {
  const s = state.menuServer;
  if (!s) return;
  if (!await confirmDanger("Remove repository?", `${s.name} leaves the sidebar. Nothing changes on the server.`, "Remove")) return;
  await Go().RemoveServer(s.url);
  if (state.view && state.view.type === "browse" && state.view.server === s.url) {
    state.view = null;
    store("last", "");
    showView("welcome");
  }
  await reloadLists();
};

// ---- A file in Changes ------------------------------------------------------------------
//
// About the file whose diff is shown (a right-click picks it first). The
// buttons above the diff (Merge…, History, Blame) are the ones used most;
// the menu has them too, so everything for a file is in one place.

function menuFile() {
  return state.view && state.view.type === "wc" && state.changes.find(c => c.path === state.diffPath);
}

$("fileMenu")._prepare = () => {
  const ch = menuFile();
  if (!ch) return;
  for (const b of $("fileMenu").querySelectorAll("[data-for]")) b.hidden = $(b.dataset.for).hidden;
  const fresh = ch.item === "unversioned";
  $("fmAdd").hidden = !fresh;
  $("fmIgnore").hidden = !fresh;
  $("fmChangelist").hidden = !canChangelist(ch);
  $("fmChangelist").textContent = ch.changelist ? "Changelist…" : "Put in a changelist…";
  $("fmRevert").hidden = !localChange(ch) || fresh;
};

Object.assign(commands, {
  fileFolder: () => {
    const ch = menuFile();
    if (ch) Go().Open(state.view.path, ch.path.includes("/") ? ch.path.slice(0, ch.path.lastIndexOf("/")) : "");
  },
  fileMerge: () => $("mergeFileBtn").click(),
  fileBlame: () => $("blameFileBtn").click(),
  fileHistory: () => $("historyFileBtn").click(),
  fileAdd: () => { const ch = menuFile(); if (ch) flow(() => addFiles([ch])); },
  fileIgnore: () => { const ch = menuFile(); if (ch) flow(() => ignoreFiles([ch])); },
  fileChangelist: () => { const ch = menuFile(); if (ch) flow(() => changelistFiles([ch])); },
  fileRevert: () => { const ch = menuFile(); if (ch) flow(() => revertFiles([ch])); },
});

// ---- A branch or tag in Branches (its ⋯ or a right-click; js/branches.js fills it in) ------------

Object.assign(commands, {
  branchCompare: () => { const br = state.menuBranch; if (br) flow(() => openCompare({ url: br.url, rev: 0, label: branchLabel(br) })); },
  branchMerge: () => { const br = state.menuBranch; if (br) flow(() => openMerge(br)); },
  branchDelete: () => { const br = state.menuBranch; if (br) flow(() => deleteBranch(br)); },
});
