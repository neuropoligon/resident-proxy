//go:build windows

package main

import (
	"context"
	"errors"
	"log"
	"runtime"
	"sync"
	"time"

	"exitnode/internal/buildinfo"
	"exitnode/internal/update"
	"github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

type roleUpdateState struct {
	Current   string `json:"current"`
	Available string `json:"available,omitempty"`
	Status    string `json:"status,omitempty"`
}

type roleUpdater struct {
	mu      sync.Mutex
	state   roleUpdateState
	release *update.WindowsRelease
}

func (u *roleUpdater) snapshot() roleUpdateState {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.state
}

func (u *roleUpdater) check() {
	u.mu.Lock()
	if u.state.Status == "update_checking" || u.state.Status == "update_preparing" {
		u.mu.Unlock()
		return
	}
	if _, ok := currentInstalledExe(); !ok || runtime.GOARCH != "amd64" {
		u.state.Status = "update_portable"
		u.mu.Unlock()
		return
	}
	u.state.Status, u.state.Available = "update_checking", ""
	u.release = nil
	u.mu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 24*time.Second)
		defer cancel()
		release, err := update.WindowsInstaller(ctx, buildinfo.Version, false)
		u.mu.Lock()
		defer u.mu.Unlock()
		switch {
		case errors.Is(err, update.ErrNoNewVersion):
			u.state.Status = "update_current"
		case errors.Is(err, update.ErrNoInstaller), errors.Is(err, update.ErrSignature), errors.Is(err, update.ErrVersion):
			u.state.Status = "update_invalid"
		case err != nil:
			log.Printf("check Windows update: %v", err)
			u.state.Status = "update_check_error"
		default:
			u.release = release
			u.state.Status = "update_available"
			u.state.Available = release.Manifest.Version
		}
	}()
}

func (u *roleUpdater) install(closeChooser func()) {
	u.mu.Lock()
	release := u.release
	if release == nil || u.state.Status == "update_preparing" {
		u.mu.Unlock()
		return
	}
	u.state.Status = "update_preparing"
	u.mu.Unlock()
	go func() {
		if status := startWindowsUpdate(release); status != "" {
			u.mu.Lock()
			u.state.Status = status
			u.mu.Unlock()
			return
		}
		closeChooser()
	}()
}

// GPT: Bind updates only to the embedded chooser; all downloads and installs run outside its UI thread.
func bindRoleUpdater(view webview2.WebView, status string, ready windows.Handle) (*roleUpdater, error) {
	u := &roleUpdater{state: roleUpdateState{Current: buildinfo.Version, Status: status}}
	var readyOnce sync.Once
	if err := view.Bind("readExitnodeUpdate", func() roleUpdateState {
		readyOnce.Do(func() {
			if ready != 0 {
				_ = windows.SetEvent(ready)
			}
		})
		return u.snapshot()
	}); err != nil {
		return nil, err
	}
	if err := view.Bind("checkExitnodeUpdate", u.check); err != nil {
		return nil, err
	}
	if err := view.Bind("installExitnodeUpdate", func() {
		u.install(func() { view.Dispatch(view.Destroy) })
	}); err != nil {
		return nil, err
	}
	return u, nil
}

func (u *roleUpdater) blocksRoleLaunch() bool {
	if u.snapshot().Status == "update_preparing" {
		return true
	}
	_, root, err := updatePaths()
	_, installed := currentInstalledExe()
	return err == nil && installed && updateLocked(root)
}
