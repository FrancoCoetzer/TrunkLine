//go:build windows

package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/sys/windows/registry"
)

// explorerClasses is where the menu goes (the tests use another key), and
// explorerSettings where integrate notes that the user took the menu out, so
// an install or an update doesn't put it back.
var (
	explorerClasses  = `Software\Classes`
	explorerSettings = `Software\TrunkLine`
)

// integrateExplorer is `trunkline integrate` on Windows. setup: run by the
// setup and the .msi; it adds the menu unless the user removed it before, and
// with remove (uninstalling) it removes the menu and forgets that choice.
func integrateExplorer(remove, setup bool, out io.Writer) int {
	switch {
	case setup && remove:
		_, err := removeExplorerMenu()
		_ = registry.DeleteKey(registry.CURRENT_USER, explorerSettings)
		return exitFor(err, out)
	case setup && userRemovedMenu():
		fmt.Fprintln(out, "Windows Explorer: you removed the TrunkLine menu before, so it stays out. trunkline integrate adds it again.")
		return 0
	case remove:
		found, err := removeExplorerMenu()
		if err == nil {
			err = noteRemoved(true)
		}
		if err == nil && found {
			fmt.Fprintln(out, "Windows Explorer: removed the TrunkLine menu.")
		} else if err == nil {
			fmt.Fprintln(out, "No TrunkLine menus to remove.")
		}
		return exitFor(err, out)
	}
	exe, err := os.Executable()
	if err == nil {
		err = writeExplorerMenu(explorerMenu(exe))
	}
	if err == nil {
		err = noteRemoved(false)
	}
	if err == nil {
		fmt.Fprintln(out, "Windows Explorer: added the TrunkLine menu. Right-click a file or a folder (on Windows 11: Shift+right-click).")
	}
	return exitFor(err, out)
}

func exitFor(err error, out io.Writer) int {
	if err != nil {
		fmt.Fprintf(out, "Windows Explorer: %v\n", err)
		return 1
	}
	return 0
}

// writeExplorerMenu replaces the menu with keys; a TrunkLine key that
// integrate didn't write (someone's own) is left alone, and that's an error.
func writeExplorerMenu(keys []explorerKey) error {
	if _, err := removeExplorerMenu(); err != nil {
		return err
	}
	for _, k := range keys {
		key, _, err := registry.CreateKey(registry.CURRENT_USER, explorerClasses+`\`+k.Path, registry.SET_VALUE)
		if err != nil {
			return err
		}
		for name, v := range k.Values {
			if err == nil {
				err = key.SetStringValue(name, v)
			}
		}
		for name, v := range k.DWords {
			if err == nil {
				err = key.SetDWordValue(name, v)
			}
		}
		key.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// removeExplorerMenu deletes the submenus integrate wrote; found tells
// whether there were any.
func removeExplorerMenu() (found bool, err error) {
	for _, root := range explorerRoots() {
		path := explorerClasses + `\` + root
		k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
		if errors.Is(err, registry.ErrNotExist) {
			continue
		} else if err != nil {
			return found, err
		}
		by, _, _ := k.GetStringValue("WrittenBy")
		k.Close()
		if by != writtenBy {
			return found, fmt.Errorf("HKCU\\%s wasn't written by trunkline integrate: left as it is", path)
		}
		if err := deleteKeyTree(registry.CURRENT_USER, path); err != nil {
			return found, err
		}
		found = true
	}
	return found, nil
}

// deleteKeyTree deletes a key with everything under it.
func deleteKeyTree(root registry.Key, path string) error {
	k, err := registry.OpenKey(root, path, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return err
	}
	subs, err := k.ReadSubKeyNames(-1)
	k.Close()
	if err != nil {
		return err
	}
	for _, s := range subs {
		if err := deleteKeyTree(root, path+`\`+s); err != nil {
			return err
		}
	}
	return registry.DeleteKey(root, path)
}

func userRemovedMenu() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, explorerSettings, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, _ := k.GetStringValue("ExplorerMenu")
	return v == "removed"
}

func noteRemoved(removed bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, explorerSettings, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if removed {
		return k.SetStringValue("ExplorerMenu", "removed")
	}
	if err := k.DeleteValue("ExplorerMenu"); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}
