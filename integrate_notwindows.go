//go:build !windows

package main

import "io"

// integrateExplorer is the Windows Explorer menu (integrate_windows.go).
func integrateExplorer(remove, setup bool, out io.Writer) int { return 0 }
