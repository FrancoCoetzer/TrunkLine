# Using TrunkLine

TrunkLine is built around one idea: **the everyday work should take no
thought, and everything else should be there when you need it.** You can
commit and update all day without opening a menu. The deeper tools (merging,
locks, patches, blame, properties) stay out of the way until a file or a
task calls for them.

This guide follows the same order: the everyday loop first, then the rest,
one section per task. Press **F1** in the app for every keyboard shortcut.

## Contents

- [Getting started](#getting-started)
- [The everyday loop](#the-everyday-loop)
- [When you need more](#when-you-need-more)
  - [Conflicts](#conflicts)
  - [History, blame and comparing](#history-blame-and-comparing)
  - [Branches, tags and merging](#branches-tags-and-merging)
  - [Locking files you can't merge](#locking-files-you-cant-merge)
  - [Organising your changes](#organising-your-changes)
  - [Patches](#patches)
  - [Properties and externals](#properties-and-externals)
  - [Working with the repository directly](#working-with-the-repository-directly)
  - [Big repositories](#big-repositories)
- [From your file manager](#from-your-file-manager)
- [From a terminal file manager](#from-a-terminal-file-manager)
- [From the terminal](#from-the-terminal)
- [Keyboard](#keyboard)
- [Coming from TortoiseSVN](#coming-from-tortoisesvn)
  - [Your project's TortoiseSVN settings](#your-projects-tortoisesvn-settings)
- [When something goes wrong](#when-something-goes-wrong)

## Getting started

The first screen offers two ways in:

- **Add an existing working copy**: pick a folder you already checked out
  (with TortoiseSVN, the command line, anything). Nothing is converted or
  moved: TrunkLine runs the same `svn` you would.
- **Add a repository**: give a URL. You can then browse it and check out
  any folder (`trunk`, a branch, a tag) into a folder of your choice.

A working copy can also come from your file manager: right-click its folder
and pick **Open With → TrunkLine** (Linux), or drag the folder onto
TrunkLine's window. Either one adds it to the sidebar if it's new and opens
it. A file works too: it opens the working copy the file is in. A folder
that isn't a working copy yet gets two offers: **Check out into it** (bring
a repository folder's files into it; files already there are kept) or
**Import it** (commit its files into a new folder in a repository, and keep
working in it).

Both end up in the sidebar: **Working copies** (your checkouts) and
**Repositories** (saved URLs to browse). Click one to open it.

If the server asks for a login, a login dialog opens and TrunkLine retries.
A server with a company or self-signed certificate asks once whether to
trust it.

## The everyday loop

Most days you only need the **Changes** tab and two buttons. The line next
to the working copy's name says where you are and what comes next: "2 files
changed on the server: update before you commit", "3 changes to commit",
"1 conflict: resolve it before you commit" or "Up to date".

1. **Update** (top right) brings in what others committed. The button shows
   how many files changed on the server, checked in the background, and
   lights up when it's worth pressing.
2. **Edit** your files in your usual editor. TrunkLine notices.
3. **Changes** lists what you changed, in groups: **Conflicts** first (if
   an update left any), then **Changes**, your **changelists**, **New
   files** svn doesn't know yet, and **On the server** (after **Check the
   server for changes**). Click a file (or move with ↑ ↓) to see its diff on
   the right.
4. **Tick** what to commit (Space ticks the selected file), type a message
   and press **Commit** or **Ctrl+Enter**. The button says how much goes in
   and where: "Commit 3 changes to trunk".

A changed **picture** (PNG, JPEG, GIF, WebP, SVG, BMP) shows as pictures
rather than a text diff: **Side by side**, **Swipe** (drag the divider
between before and after), **Onion skin** (after over before, as
see-through as you like) or **Difference** (the pixels that changed, in
magenta, with a count). Each side shows its size in pixels and bytes, and
the view you pick is kept for the next picture. An SVG also has a **Text
diff** button. The same works in **Compare**, and for a picture you pick
in a revision in **History** (before and after that revision; a renamed
picture is compared with the one it was copied from).

Things TrunkLine does for you so you don't have to think about them:

- New files you tick are added, and files you deleted from disk are deleted
  in the repository, as part of the commit. **Add all** in the New files
  heading adds them without committing (the ticked ones, if you ticked some).
- A file you renamed in your file manager shows up as a missing file plus a
  new one; **Record as renames** keeps its history.
- Files you never want to commit (build output, logs): **Ignore…** in the
  New files heading ignores them (the ticked ones, or all) by name or by
  extension, here or in subfolders.
- A file that still has conflict markers (`<<<<<<<`) can't be committed or
  marked resolved by accident.
- Conflicts wait in their own group at the top, with the choices to resolve
  them; Commit stays off while a ticked file is in conflict.

Undo before committing: tick files and press **Revert…** (above the list).

## When you need more

Everything below is a click away from where you already are: a button above
the diff, a tab, or a menu. Each thing has its own menu, on a right-click or
its **⋯** button:

- **A file** in Changes (or ⋯ above its diff): Open, Show in its folder,
  Blame, History, Add, Ignore, changelist, Rename or move, Properties, and
  Revert last.
- **A working copy or a repository** in the sidebar: Open, Open the folder,
  Copy the path or URL, and **Remove from the list…** last (asks first; the
  files and the server stay as they are).
- **The open working copy** (⋯ next to Update): check the server, browse
  the repository, patches, choose folders, clean up.

### Conflicts

An update, switch or merge that conflicts is pointed out, and the files are
marked in Changes.

- **Merge…** (above the diff of a conflicted file) opens the merge editor:
  for each conflict pick **Mine**, **Theirs**, **Mine, then theirs**,
  **Theirs, then mine**, or **Edit…** it by hand. **Next conflict** jumps
  ahead, **Show the original** adds the common ancestor, and **Save and mark
  resolved** finishes.
- For whole files: tick them, choose how in the box next to **Resolve**
  (keep mine, take theirs, or mark your edited file resolved), then press
  **Resolve**.

### History, blame and comparing

- **History** (Ctrl+2) is the log of the working copy. Search it by message,
  author or changed path; **Load more** goes further back.
- The first search of a folder's history saves a copy of its log on your
  computer, so later searches only ask the server for the revisions since
  and answer at once (tried on a local repository of 100,000 revisions; not
  yet against a real server far away, so reports are welcome). The copy is
  fetched again in full once a week, so edited log messages show up. It
  lives in `~/.cache/trunkline/log` (Windows: `%LocalAppData%\trunkline\log`;
  the Flatpak and snap keep their own cache folder); deleting it is safe.
- Click a revision to see its message and files; click a file to see what
  that revision changed in it.
- On a revision: **Undo this commit…** takes its changes back out as local
  changes for you to check and commit; **Tag this revision…** marks it as a
  release.
- **History** and **Blame** above a diff do the same for one file. Blame
  shows who last changed each line and when, newest changes highlighted;
  click a revision for its message. svn reads every version of the file
  for it, so a file with a long history takes a while, longer over a slow
  connection; closing the window stops it.
- **Compare** a revision, branch or tag with another ("what changed since
  v1.0?"); **⇄ Swap** turns it round.
- **Side by side** (above a diff, or the View menu for everywhere) shows old
  and new next to each other.
- **Revision graph** (View menu, or **Graph** on Branches) draws trunk,
  branches, merges and tags over time, over the whole history. The newest
  300 commits are all drawn; before those, only the commits where a branch
  was made, merged, tagged or deleted, with a row such as "⋯ 9,998 commits"
  for each run in between (History lists every commit). Merges are looked
  for in each branch's last 300 commits. It saves a copy of the project's
  history the first time it opens, so only that first opening is slow in a
  big repository.

### Branches, tags and merging

The **Branches** tab (Ctrl+3) lists trunk, branches and tags with their last
change. The header shows which one you're on.

- **Switch** to another branch: your local changes come along. Each row's
  ⋯ (or a right-click) has the rest: Compare…, Merge into mine…, and
  Delete… last.
- **New branch…** / **New tag…** from the latest revision or from your
  working copy's.
- **Merge into mine…** (a branch's ⋯, or right-click its row) lists the
  commits of that branch you don't have yet. Take
  all of them (keep a branch up to date, or bring a finished one back) or
  tick just some (cherry-pick). svn remembers what was merged, so nothing is
  merged twice. The result lands as local changes with the message filled
  in: check, then commit, or **Revert** to back out.
- Repository without the trunk/branches/tags layout? **Switch to a URL…**
  (⋯ at the right of the Branches toolbar). Server address changed (http to
  https, a new name)? **The server moved…**, in the same menu.

### Locking files you can't merge

CAD models, Office documents, images: two people editing the same one can't
be merged afterwards. Lock it first.

- The **Locks** tab (Ctrl+4) lists files that need a lock (read-only until
  you lock them) and who holds which lock, with their note.
- **Lock** / **Unlock**, or **Lock a file…** for one not in the list.
- Committing releases your locks, unless you tick **Keep my locks**.
- Taking over someone else's lock asks first, and tells you whose it is.

### Organising your changes

- **Changelist…**: group changed files under a name ("login fix") to commit
  them apart from your other work. Each group gets a heading in Changes whose
  box ticks the whole group.
- **Show unversioned files** (View menu, or **Hide** / **Show** in the New
  files heading) hides or shows files svn doesn't know about.
- **Rename or move…** (a file's menu) or **Rename or move a file or
  folder…** (⋯ next to Update) moves it with its history.

### Patches

From the **⋯** menu:

- **Save ticked changes as a patch…**: send someone your changes without
  committing. New, deleted and binary files and property changes are included.
- **Apply a patch…**: checks first and says which files it would change and
  which parts won't fit. Patches work with `svn patch` and TortoiseSVN too.

### Properties and externals

**Properties…** (a file's menu, or **Properties of the top folder** in ⋯) shows
a file's or folder's svn properties with a short explanation of each one svn
knows: line endings, needs-lock, ignore lists, and your own. `svn:externals`
(folders fetched from elsewhere) is edited as a table of URL, revision and
folder. Like any change, properties are shared by committing them.

### Working with the repository directly

Open a saved repository from the sidebar to browse it. From there, without a
working copy:

- **Check out this folder**, **Export** (a plain copy, no link to svn), or
  **Import folder here…** (commit a folder from your computer; by default it
  then becomes your working copy).
- **New folder…**, **Rename or move…**, **Delete…** and **Copy URL**, each
  as one commit.
- Click a file to see its blame.

### Big repositories

- Check out only the top folder, then **Choose folders…** (⋯) to tick the
  folders you want and untick the ones you don't. They stay in the
  repository; you just don't download them.
- **Check the server for changes** (⋯) shows what an update would bring in
  without changing anything.
- **Clean up** (⋯) if an operation was interrupted and svn says the working
  copy is locked.
- History's search and the revision graph keep a copy of the log on your
  computer (see History above), so only the first search is slow.
- A very long Changes list (thousands of files) shows 500 at a time and
  more as you scroll; **Show all** draws the rest at once. **All** ticks
  every one, shown or not.

## From your file manager

On Linux, TrunkLine can add a **TrunkLine** submenu to the file manager's
right-click menu: Commit, Update, Show log, Diff, Blame, Add, Revert, Lock
and Release lock, each opening TrunkLine at that task (as the commands
below do). Outside a working copy, a folder gets **Check out or import…**.
With the .deb or .rpm the menus are installed for everyone already
(Thunar's excepted: its menu file is each user's own). Otherwise, or for
Thunar, set it up once for your user: **Preferences > File manager menus >
Add the menus**, or from a terminal:

```sh
trunkline integrate          # adds the menu to the file managers it finds
trunkline integrate --remove # takes it out again
```

From the Flatpak or snap, use the Preferences button. A sandboxed app can't
see which file managers you have, so it adds the menu for all of them (the
unused ones do nothing); Thunar's only if you have custom actions already
(`~/.config/Thunar/uca.xml`). The snap needs permission for the menu
folders once: `sudo snap connect trunkline:file-manager-menus`. The status
emblems need `svn` installed on your system too (the Flatpak and snap bring
their own, which the file manager can't use).

Supported so far:

- **Nautilus** (GNOME Files), which needs its Python support (`sudo apt
  install python3-nautilus`, Fedora: `nautilus-python`). Restart it
  afterwards with `nautilus -q`.
- **Nemo** (Cinnamon, Linux Mint) and **Caja** (MATE), the same way: they
  need `nemo-python` or `python3-caja` (Fedora: `nemo-python`,
  `caja-python`); restart with `nemo -q` or `caja -q`.
- **Thunar** (XFCE). TrunkLine adds its items to Thunar's custom actions
  (`~/.config/Thunar/uca.xml`), next to your own, which it leaves as they
  are; `--remove` takes only TrunkLine's out. Like Dolphin, it shows the
  same items everywhere. Restart Thunar with `thunar -q`.
- **PCManFM-Qt** (LXQt) and **PCManFM** (LXDE): a TrunkLine submenu from
  file-manager actions in `~/.local/share/file-manager/actions`, the same
  items everywhere. Close PCManFM-Qt's windows and open it again.
- **elementary Files**: Commit, Update, Show log and Open in TrunkLine, as
  Contractor items (`~/.local/share/contractor`). Files shows these
  directly in its menu rather than in a submenu, so only the everyday four.
- **Dolphin** and Konqueror (KDE). Dolphin can't tell whether a file is in a
  working copy, so the menu shows the same items everywhere; outside a
  working copy they offer a checkout or an import. For svn status icons on
  files, install KDE's `dolphin-plugins` and turn on its Subversion plugin
  in Dolphin's settings.

Run `trunkline integrate` again after moving TrunkLine: the menu runs the
program from where it was then.

**Status on files** (Nautilus, Nemo and Caja): files that need attention get
a small emblem: **!** modified (on a folder: something inside it changed),
**×** in conflict, a **lock** for files you have locked. Other files stay
plain. For the details, turn on the **SVN** column in list view (Nautilus:
the view options' column chooser): Normal, Modified, Added, Unversioned,
Conflict, Locked, Changes inside. TrunkLine reads the status in the
background, one `svn status` per working copy, so a change shows a moment
after you save. Locks taken by other people need the server, so they show in
TrunkLine's Locks tab, not here.

**Help wanted:** the menus for Nautilus, Dolphin and Thunar, and the status
emblems in Nautilus, have been tried by hand. Those for Nemo, Caja,
PCManFM-Qt, PCManFM and elementary Files (and the status in Nemo and Caja)
come from the same code and are checked by tests, but nobody has tried them
in those file managers yet. Nor has anyone tried "Add the menus" from the
Flatpak or the snap. If you use one, please tell us how it went, whether
it works or not: [open an issue](https://github.com/FrancoCoetzer/TrunkLine/issues).

Every file manager also has **Open With → TrunkLine** on folders, with no
setup, and you can drag a folder onto TrunkLine's window.

### Windows Explorer

The setup (the .exe or the .msi) adds a **TrunkLine** submenu to
Explorer's right-click menu, for you: on a file, on a folder, and on the
empty space inside an open folder (and on the desktop). On Windows 11 it's
in the full, classic menu: **Shift+right-click** (or **Show more options**,
on the Windows versions that still have it). The items are
the same as on Linux, each opening TrunkLine at that task. Explorer can't
tell whether a file is in a working copy without a shell extension, so the
menu shows the same items everywhere; outside a working copy, **Open in
TrunkLine** offers a checkout or an import.

Don't want it? **Preferences > Explorer menu > Remove them**, or
`trunkline integrate --remove`: an update then leaves it out. **Add the
menus** (or `trunkline integrate`) brings it back. It's written in your
part of the registry (`HKEY_CURRENT_USER\Software\Classes`), so it needs
no administrator rights, and uninstalling TrunkLine takes it out. With an
.msi installed for everyone (`ALLUSERS=1`), the menu is added for the user
who installed it; everyone else adds it with the Preferences button.

Windows 11's own new menu (and its **App extensions** list) only takes a
different kind of extension, packaged with the app; that's planned.

**Not tried yet:** selecting several files (Explorer then runs the item once
per file, up to 15) and the .msi's menu. Reports welcome:
[open an issue](https://github.com/FrancoCoetzer/TrunkLine/issues).

## From a terminal file manager

ranger, lf, nnn and yazi have no menus to add to, but a few lines in their
config give the same actions on keys. Each snippet uses the same keys:
**T** (in nnn: **;**) then **c** commit, **l** show log, **d** diff, **b**
blame, on the selected files or the highlighted one; **u** update and **o**
open, on the folder you're in. Flatpak and snap users: put `flatpak run
io.github.FrancoCoetzer.TrunkLine` or `snap run trunkline` where it says
`trunkline`.

**ranger** (`~/.config/ranger/rc.conf`):

```
map Tc shell -f trunkline commit -- %s
map Tl shell -f trunkline log -- %s
map Td shell -f trunkline diff -- %s
map Tb shell -f trunkline blame -- %s
map Tu shell -f trunkline update -- %d
map To shell -f trunkline open -- %d
```

**lf** (`~/.config/lf/lfrc`):

```
cmd trunkline-on-files &{{
    set -f
    IFS='
'
    trunkline "$1" -- $fx
}}
map Tc trunkline-on-files commit
map Tl trunkline-on-files log
map Td trunkline-on-files diff
map Tb trunkline-on-files blame
map Tu &trunkline update -- "$PWD"
map To &trunkline open -- "$PWD"
```

**nnn** (in your shell's startup file, e.g. `~/.bashrc`; add these to any
`NNN_PLUG` you already have, separated by `;`, and change a key if it's
taken):

```sh
export NNN_PLUG='c:-!&trunkline commit -- "$nnn";l:-!&trunkline log -- "$nnn";d:-!&trunkline diff -- "$nnn";b:-!&trunkline blame -- "$nnn";u:-!&trunkline update -- "$PWD";o:-!&trunkline open -- "$PWD"'
```

**yazi** (`~/.config/yazi/keymap.toml`; versions before 25.5 call the
section `manager` instead of `mgr`):

```toml
[[mgr.prepend_keymap]]
on   = ["T", "c"]
run  = 'shell --orphan -- trunkline commit -- "$@"'
desc = "TrunkLine: commit"

[[mgr.prepend_keymap]]
on   = ["T", "l"]
run  = 'shell --orphan -- trunkline log -- "$@"'
desc = "TrunkLine: log"

[[mgr.prepend_keymap]]
on   = ["T", "d"]
run  = 'shell --orphan -- trunkline diff -- "$@"'
desc = "TrunkLine: diff"

[[mgr.prepend_keymap]]
on   = ["T", "b"]
run  = 'shell --orphan -- trunkline blame -- "$@"'
desc = "TrunkLine: blame"

[[mgr.prepend_keymap]]
on   = ["T", "u"]
run  = 'shell --orphan -- trunkline update -- "$PWD"'
desc = "TrunkLine: update"

[[mgr.prepend_keymap]]
on   = ["T", "o"]
run  = 'shell --orphan -- trunkline open -- "$PWD"'
desc = "TrunkLine: open"
```

The ranger, lf and nnn snippets were tried in ranger 1.9.4, lf 38 and nnn 5.1;
the yazi one hasn't been tried yet. If it works for you, or doesn't, please
[open an issue](https://github.com/FrancoCoetzer/TrunkLine/issues).

## From the terminal

`trunkline <action> <paths>` opens TrunkLine at that task, in the working
copy that holds the paths (added to the sidebar if it's new). Paths default
to the current folder. If TrunkLine is already open, its window takes the
task: there's only ever one window.

| Command | What happens |
|---|---|
| `trunkline` or `trunkline <path>` | Opens the working copy |
| `trunkline commit [paths]` | Changes, with those files ticked and the message box ready |
| `trunkline update` | Updates the working copy |
| `trunkline log [path]` | History of the working copy, or of one file or folder |
| `trunkline diff <file>` | The diff of a changed file |
| `trunkline blame <file>` | Blame for the file |
| `trunkline lock <files>` / `unlock <files>` | Lock (asks for a note) / release your locks |
| `trunkline revert [paths]` | Revert, after asking first |
| `trunkline add [paths]` | Adds new files |

Nothing happens without the window showing it: revert still asks, and commit
waits for your message. `trunkline --help` lists the actions.

Where `trunkline` is: on PATH with the .deb and .rpm; `flatpak run
io.github.FrancoCoetzer.TrunkLine commit .` for the Flatpak;
`snap run trunkline commit .` for the snap; on Windows, `trunkline.exe` in
the folder you installed it to.

## Keyboard

Press **F1** for the full list. The ones worth learning:

| Keys | What |
|---|---|
| Ctrl+Enter | Commit (in the message box) |
| Ctrl+1 … Ctrl+4 | Changes, History, Branches, Locks |
| ↑ ↓ Home End | Move through a list (shows the diff or revision) |
| Space | Tick or untick |
| Enter | Open the file |
| F5 | Refresh |
| Alt+F / Alt+V / Alt+H | File, View, Help menus |
| Ctrl+, | Preferences |
| Ctrl+= / Ctrl+− / Ctrl+0 | Zoom |
| Esc | Close a dialog, menu or message |

## Coming from TortoiseSVN

Your working copies work as they are: add them with **Add an existing
working copy**. Where things are:

| TortoiseSVN | TrunkLine |
|---|---|
| SVN Commit… | Changes tab: tick, message, Ctrl+Enter |
| SVN Update | Update button |
| Check for modifications | Changes tab (always up to date); ⋯ → Check the server for changes |
| Show log | History tab |
| Blame… | Blame above the diff |
| Diff / Diff with previous version | Click the file in Changes or History |
| Revision graph | View → Revision graph |
| Branch/tag… | Branches → New branch… / New tag… |
| Switch… | Branches → Switch |
| Merge… | Branches → a branch's ⋯ → Merge into mine… |
| Edit conflicts / Resolved… | Merge… above the diff / Resolve |
| Get lock… / Release lock | Locks tab |
| Revert… | Revert |
| Add to ignore list | Ignore… |
| Create patch… / Apply patch… | ⋯ → Save ticked changes as a patch… / Apply a patch… |
| Properties | Properties… in the file's menu (right-click) |
| Relocate… | Branches → ⋯ → The server moved… |
| Repo-browser | Repositories in the sidebar |
| Clean up… | ⋯ → Clean up |

### Your project's TortoiseSVN settings

Teams often set TortoiseSVN's project properties on their folders. TrunkLine
reads them from the working copy's top folder and the folders above it in
the repository (set them with **Properties**, like any property):

- **Issue tracker** (`bugtraq:url`, `bugtraq:logregex`, `bugtraq:message`):
  issue numbers in log messages are links to the issue in History and Blame.
  With `bugtraq:message`, the commit box gets an issue field
  (`bugtraq:label`); what you type there is added to the message as that
  line, after it or before it (`bugtraq:append`), digits only unless
  `bugtraq:number` is `false`, and `bugtraq:warnifnoissue` asks before a
  commit without one. `bugtraq:url` may start with `^/` (the repository
  root) or `/` (its server); only web pages are opened.
- **Commit messages**: `tsvn:logtemplate` (or `tsvn:logtemplatecommit`) fills
  an empty commit box, `tsvn:logminsize` is the shortest message allowed, and
  `tsvn:logwidthmarker` draws a line at that column (long lines then run past
  it rather than wrap).
- **Lock notes**: `tsvn:logtemplatelock` and `tsvn:lockmsgminsize`.

Not used: the templates for branches, imports and other actions, the
issue-tracker plugins (`bugtraq:provideruuid`), `tsvn:autoprops` and the
rest. Settings on a subfolder inside the working copy aren't read, only
the top folder's and those above it. The regular expressions are read as
JavaScript's, which is close to TortoiseSVN's but not identical. These were
tried against test repositories, not a real team's set-up yet: if yours
doesn't behave as it does in TortoiseSVN, please [open an
issue](https://github.com/FrancoCoetzer/TrunkLine/issues).

## When something goes wrong

- **"Working copy locked"** after a crash or a cancelled operation: ⋯ →
  **Clean up**.
- **Login keeps being asked for**: TrunkLine keeps the password for the
  session only. For svn to remember it, set up a keyring (GNOME Keyring or
  KWallet on Linux; Windows does this itself).
- **svn not found** (Windows): install TortoiseSVN with "command line client
  tools" ticked, or SlikSVN.
- Anything else: **Help → Report a problem…**.
