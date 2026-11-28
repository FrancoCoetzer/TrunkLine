# TrunkLine's menu in __FM__: right-click > TrunkLine.
# (One file for Nautilus, Nemo and Caja: they share the extension API.)
#
# Written by `trunkline integrate` from TrunkLine's list of actions; it is
# rewritten on the next run, so changes here don't last. `trunkline integrate
# --remove` takes it out. Each item only runs TrunkLine's command line
# (`trunkline <action> <paths>`); TrunkLine's window does the rest.
#
# Menus are built on every right-click, so they never run svn: whether a path
# is in a working copy comes from looking for a .svn folder above it. The
# status emblems and the "SVN" column (TrunkLineStatus, at the end) run svn
# in the background, once per working copy, never while Nautilus waits.
# Also loads in the older API (Nautilus < 43, Nemo, Caja: methods take the
# window first).

import importlib
import json
import os
import time
import xml.etree.ElementTree as ET

import gi

FILE_MANAGER = "__FM__"
for _version in {"Nautilus": ("4.1", "4.0", "3.0"), "Nemo": ("3.0",), "Caja": ("2.0",)}[FILE_MANAGER]:
    try:
        gi.require_version(FILE_MANAGER, _version)
        break
    except ValueError:
        pass
from gi.repository import Gio, GLib, GObject  # noqa: E402

FM = importlib.import_module("gi.repository." + FILE_MANAGER)

COMMAND = json.loads(r'''__COMMAND__''')
ACTIONS = json.loads(r'''__ACTIONS__''')


def wc_root(path):
    """The working copy that holds path (the nearest folder with .svn), or None."""
    d = path if os.path.isdir(path) else os.path.dirname(path)
    while True:
        if os.path.isdir(os.path.join(d, ".svn")):
            return d
        up = os.path.dirname(d)
        if up == d:
            return None
        d = up


def launch(action, paths):
    # "--": a path that starts with "-" is still a path
    GLib.spawn_async(COMMAND + [action, "--"] + paths, flags=GLib.SpawnFlags.SEARCH_PATH)


def menu(paths, kinds):
    """The TrunkLine submenu for paths; kinds says what each one is (file, folder, background)."""
    inside = [wc_root(p) is not None for p in paths]
    if all(inside):
        wc = True
    elif not any(inside):
        wc = False
    else:
        return []  # some in a working copy, some not: nothing fits all of them
    items = []
    for a in ACTIONS:
        if a["wc"] == wc and all(k in a["on"] for k in kinds):
            item = FM.MenuItem(name="TrunkLine::" + a["action"] + ("" if wc else "-outside"),
                                     label=a["label"], icon=a["icon"])
            item.connect("activate", lambda _item, act=a["action"]: launch(act, paths))
            items.append(item)
    if not items:
        return []
    top = FM.MenuItem(name="TrunkLine::menu", label="TrunkLine", icon="trunkline")
    sub = FM.Menu()
    top.set_submenu(sub)
    for item in items:
        sub.append_item(item)
    return [top]


def local_path(f):
    loc = f.get_location()
    return loc.get_path() if loc is not None else None


# Nemo lists extensions by name in its plugin settings.
_named = (FM.NameAndDescProvider,) if hasattr(FM, "NameAndDescProvider") else ()


class TrunkLineMenu(GObject.GObject, FM.MenuProvider, *_named):
    def get_name_and_desc(self):
        return ["TrunkLine:::Commit, update, log and more from the right-click menu"]

    def get_file_items(self, *args):
        files = args[-1]  # (files), or (window, files): Nautilus < 43, Nemo, Caja
        paths = [local_path(f) for f in files]
        if not paths or None in paths:
            return []  # nothing picked, or a file not on this computer
        return menu(paths, ["folder" if f.is_directory() else "file" for f in files])

    def get_background_items(self, *args):
        path = local_path(args[-1])  # (folder), or (window, folder)
        return menu([path], ["background"]) if path else []


# ---- Status: emblems and an "SVN" column ----------------------------------
#
# The file manager asks update_file_info for every file it shows, so this
# never waits on svn. One `svn status --xml` per working copy runs as a
# Gio.Subprocess, read asynchronously on the main loop (not a Python thread:
# the file manager holds Python's lock while its own loop runs, so a thread
# would only get to run while it happens to be calling in). Until it's back a file shows no status, and when it is, the files
# whose status changed are asked again (invalidate_extension_info). A file
# shown again more than REFRESH seconds after the last run starts another
# (the file manager asks again when a file changes), so a save shows up a
# moment later. Only what needs attention gets an emblem, and only emblem
# names the icon theme draws (Nautilus 50 has none for added or unversioned):
# those get words in the column instead.

REFRESH = 2.0  # seconds one status run is trusted for
ATTRIBUTE = "trunkline_svn"
EMBLEMS = {"conflicted": "emblem-unreadable", "modified": "emblem-important", "locked": "emblem-readonly"}
CHANGES = {"modified", "added", "deleted", "replaced", "missing", "conflicted", "obstructed"}


TIMEOUT = 120  # seconds before a status run is given up


def parse_status(out):
    """path -> status of everything `svn status --xml` lists (changed, unversioned, locked)."""
    try:
        doc = ET.fromstring(out)
    except ET.ParseError:
        return {}
    status = {}
    for e in doc.iter("entry"):
        s = e.find("wc-status")
        if s is not None and e.get("path"):
            status[os.path.normpath(e.get("path"))] = {
                "item": s.get("item"),
                "props": s.get("props"),
                "tree": s.get("tree-conflicted") == "true",
                "locked": s.find("lock") is not None,  # a lock this working copy holds
            }
    return status


class WorkingCopy:
    """The latest status of one working copy, and the files shown from it since."""

    def __init__(self, root):
        self.root = root
        self.status = None  # path -> status, once the first run is back
        self.changed_below = set()  # folders with a change somewhere inside
        self.started = 0.0
        self.running = False
        self.again = False
        self.asked = {}  # path -> (file, is it a folder, what it was told)

    def refresh(self):
        """Starts a status run (one at a time)."""
        self.running = True
        self.started = time.monotonic()
        try:
            proc = Gio.Subprocess.new(["svn", "status", "--xml", "--non-interactive", "--ignore-externals", self.root],
                                      Gio.SubprocessFlags.STDOUT_PIPE | Gio.SubprocessFlags.STDERR_SILENCE)
        except GLib.Error:
            self.done({})  # no svn: no status
            return
        timer = {}

        def give_up():
            timer.clear()
            proc.force_exit()
            return False  # once

        timer["id"] = GLib.timeout_add_seconds(TIMEOUT, give_up)

        def finished(p, result):
            if timer:
                GLib.source_remove(timer["id"])
            try:
                ok, out, _ = p.communicate_finish(result)
                status = parse_status(out.get_data()) if ok and out is not None and p.get_successful() else {}
            except GLib.Error:
                status = {}
            self.done(status)

        proc.communicate_async(None, None, finished)

    def done(self, status):
        """A new status: ask again about the files it changes."""
        self.status = status
        self.changed_below = set()
        for path, s in status.items():
            if s["item"] in CHANGES or s["props"] in ("modified", "conflicted") or s["tree"]:
                d = os.path.dirname(path)
                while len(d) >= len(self.root) and d not in self.changed_below:
                    self.changed_below.add(d)
                    d = os.path.dirname(d)
        self.running = False
        asked, self.asked = self.asked, {}
        for path, (f, is_dir, told) in asked.items():
            if self.describe(path, is_dir) != told:
                f.invalidate_extension_info()
        if self.again:
            self.again = False
            self.refresh()

    def describe(self, path, is_dir):
        """(emblems, words for the column) for a path in this working copy."""
        s = self.status.get(path)
        kinds, words = [], []
        if s is None:
            # Inside an unversioned folder svn lists only the folder.
            d = os.path.dirname(path)
            while len(d) > len(self.root):
                up = self.status.get(d)
                if up is not None and up["item"] in ("unversioned", "ignored"):
                    return ((), "Unversioned" if up["item"] == "unversioned" else "Ignored")
                d = os.path.dirname(d)
        else:
            item = s["item"]
            if item == "conflicted" or s["props"] == "conflicted" or s["tree"]:
                kinds.append("conflicted")
                words.append("Conflict")
            elif item in ("modified", "replaced") or s["props"] == "modified":
                kinds.append("modified")
                words.append("Modified")
            elif item in ("deleted", "missing", "obstructed"):
                kinds.append("modified")
                words.append(item.capitalize())
            elif item in ("added", "unversioned", "ignored"):
                words.append(item.capitalize())
            if s["locked"]:
                kinds.append("locked")
                words.append("Locked" if not words else "locked")
        if is_dir and path in self.changed_below and not {"conflicted", "modified"} & set(kinds):
            kinds.insert(0, "modified")
            words.insert(0, "Changes inside")
        return (tuple(EMBLEMS[k] for k in kinds), ", ".join(words) or "Normal")


COPIES = {}  # working copy root -> WorkingCopy
_roots = {}  # folder -> (its working copy root or None, when looked up)


def cached_wc_root(folder):
    """wc_root, remembered for a few seconds: it's asked for every file shown."""
    hit = _roots.get(folder)
    if hit is None or time.monotonic() - hit[1] > 10:
        hit = (wc_root(folder), time.monotonic())
        _roots[folder] = hit
    return hit[0]


class TrunkLineStatus(GObject.GObject, FM.InfoProvider, FM.ColumnProvider):
    def get_columns(self):
        return [FM.Column(name="TrunkLine::svn", attribute=ATTRIBUTE, label="SVN",
                          description="Subversion status, from TrunkLine")]

    def update_file_info(self, f):
        path = local_path(f)
        if not path or os.path.basename(path) == ".svn":
            return
        path = os.path.normpath(path)
        is_dir = f.is_directory()
        root = cached_wc_root(path if is_dir else os.path.dirname(path))
        if root is None:
            return
        wc = COPIES.get(root)
        if wc is None:
            wc = COPIES[root] = WorkingCopy(root)
        stale = time.monotonic() - wc.started > REFRESH
        if not wc.running and (wc.status is None or stale):
            wc.refresh()
        elif wc.running and stale:
            wc.again = True  # a long run may have missed this change: one more after it
        told = wc.describe(path, is_dir) if wc.status is not None else None
        wc.asked[path] = (f, is_dir, told)
        if told is not None:
            for emblem in told[0]:
                f.add_emblem(emblem)
            f.add_string_attribute(ATTRIBUTE, told[1])
