//go:build !windows

package main

func runRoleChooser() bool { return false }

func handleWindowsUpdateCommand([]string) bool { return false }
