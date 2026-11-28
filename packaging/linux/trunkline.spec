# TrunkLine's .rpm, from a binary packaging/dist.sh already built (no
# compiling here). build-rpm.sh runs rpmbuild with these defined:
#   tl_version  X.Y.Z
#   tl_bin      the trunkline binary
#   tl_here     packaging/linux (the .desktop file, and ../trunkline.svg)
#   tl_license  LICENSE
#
# The shared libraries it needs (GTK 3, WebKitGTK 4.1, glibc) become
# Requires by their sonames, which rpm reads from the binary, so the same
# package works on Fedora and openSUSE, whose package names differ.

Name:           trunkline
Version:        %{tl_version}
Release:        1
Summary:        Desktop client for Subversion (SVN)
License:        GPL-3.0-or-later
URL:            https://github.com/FrancoCoetzer/TrunkLine
Requires:       subversion
# What loads the file manager menus' Python extension, where that file
# manager is installed.
Recommends:     (nautilus-python if nautilus)
Recommends:     (nemo-python if nemo)
Recommends:     (caja-python if caja)

# A Go binary built and stripped already: no debug package, no stripping.
%global debug_package %{nil}
%global __strip /bin/true
# The menus' Python extensions are loaded by the file managers from source:
# no byte-compiled copies (they would be files not in %files).
%global __brp_python_bytecompile %{nil}
%global __os_install_post %{nil}

%description
Browse repositories, check out, see changes with diffs, commit, update,
resolve conflicts, read history, compare branches, and export and import.
Runs the svn command-line client, so it works with the same working copies.
Keeps itself up to date from the project's GitHub releases.

%install
install -D -m 0755 %{tl_bin} %{buildroot}%{_bindir}/trunkline
install -D -m 0644 %{tl_here}/trunkline.desktop %{buildroot}%{_datadir}/applications/trunkline.desktop
install -D -m 0644 %{tl_here}/../trunkline.svg %{buildroot}%{_datadir}/icons/hicolor/scalable/apps/trunkline.svg
install -D -m 0644 %{tl_license} %{buildroot}%{_datadir}/licenses/trunkline/LICENSE
# The file manager menus, for everyone (Thunar's stays per user).
%{tl_bin} integrate --system %{buildroot}%{_datadir} >/dev/null

%files
%{_bindir}/trunkline
%{_datadir}/applications/trunkline.desktop
%{_datadir}/icons/hicolor/scalable/apps/trunkline.svg
%{_datadir}/licenses/trunkline/LICENSE
%{_datadir}/nautilus-python/extensions/trunkline.py
%{_datadir}/nemo-python/extensions/trunkline.py
%{_datadir}/caja-python/extensions/trunkline.py
%{_datadir}/kio/servicemenus/trunkline-*.desktop
%{_datadir}/file-manager/actions/trunkline*.desktop
%{_datadir}/contractor/trunkline-*.contract
