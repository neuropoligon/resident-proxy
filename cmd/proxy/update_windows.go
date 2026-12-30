//go:build windows

package main

import (
	"context"
	"errors"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"exitnode/internal/buildinfo"
	"exitnode/internal/update"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	updateWorkerCommand = "windows-update-worker"
	updateReopenCommand = "windows-update-reopen"
)

// GPT: Prepare and verify both installers before handing off the running chooser.
func startWindowsUpdate(release *update.WindowsRelease) string {
	installed, root, err := updatePaths()
	if err != nil || runtime.GOARCH != "amd64" {
		return "update_error"
	}
	lock, err := openUpdateLock(root)
	if err != nil {
		return "update_busy"
	}
	defer windows.CloseHandle(lock)
	if !registeredVersion(installed, buildinfo.Version) {
		return "update_portable"
	}
	if installedAppInUse(installed, uint32(os.Getpid())) {
		return "update_close_roles"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	old, err := update.WindowsInstaller(ctx, buildinfo.Version, true)
	if err != nil {
		return "update_no_recovery"
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "update_error"
	}
	stage, err := os.MkdirTemp(root, "stage-")
	if err != nil {
		return "update_error"
	}
	accepted := false
	defer func() {
		if !accepted {
			_ = os.RemoveAll(stage)
		}
	}()
	if err := old.Stage(ctx, filepath.Join(stage, "previous")); err != nil {
		return "update_no_recovery"
	}
	if err := release.Stage(ctx, filepath.Join(stage, "incoming")); err != nil {
		if errors.Is(err, update.ErrInstallerHash) {
			return "update_invalid"
		}
		return "update_download_error"
	}
	helper := filepath.Join(root, updateWorkerName)
	if err := copyUpdateHelper(installed, helper); err != nil {
		return "update_error"
	}
	parent, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, true, uint32(os.Getpid()))
	if err != nil {
		return "update_error"
	}
	defer windows.CloseHandle(parent)
	ready, err := updateEvent()
	if err != nil {
		return "update_error"
	}
	defer windows.CloseHandle(ready)
	cmd := exec.Command(helper, updateWorkerCommand, filepath.Base(stage), release.Manifest.Version,
		updateHandleArg(parent), updateHandleArg(lock), updateHandleArg(ready))
	inheritUpdateHandles(cmd, parent, lock, ready)
	if err := cmd.Start(); err != nil {
		return "update_error"
	}
	if !waitUpdateReady(cmd, ready, 12000) {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return "update_error"
	}
	accepted = true
	_ = cmd.Process.Release()
	return ""
}

func copyUpdateHelper(source, target string) error {
	if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o700)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	return errors.Join(copyErr, out.Close())
}

func handleWindowsUpdateCommand(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case updateWorkerCommand:
		if len(args) == 6 {
			runUpdateWorker(args[1:])
		}
		return true
	case updateReopenCommand:
		if len(args) == 4 && args[2] == buildinfo.Version {
			event := parseUpdateHandle(args[1])
			_, installed := currentInstalledExe()
			if event != 0 && installed {
				defer windows.CloseHandle(event)
				runRoleChooserWindow(args[3], event)
			}
		}
		return true
	}
	return false
}

// GPT: Work outside the install directory, wait for the exact original process, and recover with its signed installer.
func runUpdateWorker(args []string) {
	installed, root, err := updatePaths()
	exe, exeErr := os.Executable()
	if err != nil || exeErr != nil || !sameWindowsPath(exe, filepath.Join(root, updateWorkerName)) {
		return
	}
	name, version := args[0], args[1]
	if filepath.Base(name) != name || !strings.HasPrefix(name, "stage-") || !update.Newer(version, buildinfo.Version) {
		return
	}
	stage := filepath.Join(root, name)
	resolved, err := filepath.EvalSymlinks(stage)
	if err != nil || !sameWindowsPath(resolved, stage) {
		return
	}
	parent, lock, ready := parseUpdateHandle(args[2]), parseUpdateHandle(args[3]), parseUpdateHandle(args[4])
	if parent == 0 || lock == 0 || ready == 0 {
		return
	}
	defer windows.CloseHandle(parent)
	defer windows.CloseHandle(lock)
	defer windows.CloseHandle(ready)
	parentExe, err := imagePath(parent)
	if err != nil || !sameWindowsPath(parentExe, installed) || !updateLocked(root) {
		return
	}
	defer os.RemoveAll(stage)
	file, err := os.OpenFile(filepath.Join(root, "last-update.log"), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return
	}
	defer file.Close()
	logger := log.New(file, "", log.LstdFlags)
	incoming, previous := filepath.Join(stage, "incoming"), filepath.Join(stage, "previous")
	if _, err := update.VerifiedSetup(incoming, version); err != nil {
		logger.Printf("incoming verification: %v", err)
		return
	}
	if _, err := update.VerifiedSetup(previous, buildinfo.Version); err != nil {
		logger.Printf("recovery verification: %v", err)
		return
	}
	if err := windows.SetEvent(ready); err != nil || !waitUpdateObject(parent, 25000) {
		logger.Print("chooser handoff failed")
		return
	}

	if installedAppInUse(installed, 0) {
		logger.Print("another role is active")
		if !reopenUpdatedChooser(installed, buildinfo.Version, "update_close_roles") {
			notifyUpdateFailure()
		}
		return
	}
	install := func(target string) error {
		if target == buildinfo.Version {
			return installWindowsRelease(previous, target, root, "rollback.log")
		}
		return installWindowsRelease(incoming, target, root, "install.log")
	}
	reopen := func(target, status string) bool {
		return reopenUpdatedChooser(installed, target, status)
	}
	if !installAndRecover(buildinfo.Version, version, install, reopen, logger) {
		notifyUpdateFailure()
	}
}

// GPT: Commit only after setup and chooser readiness; otherwise restore the previous package.
func installAndRecover(current, next string, install func(string) error, reopen func(string, string) bool, logger *log.Logger) bool {
	if err := install(next); err == nil {
		if reopen(next, "update_done") {
			logger.Printf("installed and reopened %s", next)
			return true
		}
		logger.Printf("new chooser did not start: %s", next)
	} else {
		logger.Printf("installer failed: %v", err)
	}
	if err := install(current); err != nil {
		logger.Printf("recovery installer failed: %v", err)
	}
	if reopen(current, "update_restored") {
		logger.Printf("restored and reopened %s", current)
		return true
	}
	logger.Print("recovery could not reopen the previous version")
	return false
}

func installWindowsRelease(dir, version, root, logName string) error {
	path, err := update.VerifiedSetup(dir, version)
	if err != nil {
		return err
	}
	native, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	file, err := windows.CreateFile(native, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil,
		windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(file)
	if _, err := update.VerifiedSetup(dir, version); err != nil {
		return err
	}
	cmd := exec.Command(path, "/SP-", "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/CURRENTUSER", "/LOG="+filepath.Join(root, logName))
	cmd.Dir = dir
	inheritUpdateHandles(cmd)
	return cmd.Run()
}

func registeredVersion(path, version string) bool {
	key, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Uninstall\{0BCB8086-4E14-4CF9-98F6-7BE1F3D7CEF3}_is1`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	name, _, nameErr := key.GetStringValue("DisplayVersion")
	location, _, pathErr := key.GetStringValue("InstallLocation")
	return nameErr == nil && pathErr == nil && name == version && sameWindowsPath(location, filepath.Dir(path))
}

// GPT: Require the new process to report readiness from its local chooser before committing the update.
func reopenUpdatedChooser(path, version, status string) bool {
	if !registeredVersion(path, version) {
		return false
	}
	event, err := updateEvent()
	if err != nil {
		return false
	}
	defer windows.CloseHandle(event)
	cmd := exec.Command(path, updateReopenCommand, updateHandleArg(event), version, status)
	cmd.Dir = filepath.Dir(path)
	inheritUpdateHandles(cmd, event)
	if err := cmd.Start(); err != nil {
		return false
	}
	if waitUpdateReady(cmd, event, 18000) {
		_ = cmd.Process.Release()
		return true
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	return false
}
