//go:build windows

package main

import (
	_ "embed"
	"log"
	"runtime"

	"github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

//go:embed roles_windows.html
var roleHTML string

type roleOpen struct {
	url, title, status string
}

// GPT: Use a short-lived role chooser while each role keeps its own tray and local service.
func runRoleChooser() bool { return runRoleChooserWindow("", 0) }

// GPT: Reopen only the chooser after setup and signal readiness from its native bridge.
func runRoleChooserWindow(updateStatus string, ready windows.Handle) bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	view := newRoleWindow("Exitnode", 520, 430)
	if view == nil {
		log.Print("Exitnode role chooser needs WebView2")
		return true
	}
	updater, err := bindRoleUpdater(view, updateStatus, ready)
	if err != nil {
		log.Printf("role chooser update: %v", err)
		view.Destroy()
		return true
	}
	var selected roleOpen
	if err := view.Bind("chooseExitnodeRole", func(role, invitation string) string {
		if updater.blocksRoleLaunch() {
			return "update_busy"
		}
		next := chooseRole(role, invitation)
		if next.status == "" {
			selected = next
			view.Destroy()
		}
		return next.status
	}); err != nil {
		log.Printf("role chooser: %v", err)
		view.Destroy()
		return true
	}
	view.SetHtml(roleHTML)
	view.Run()
	if selected.url != "" {
		panel := newRoleWindow(selected.title, 720, 660)
		if panel != nil {
			panel.Navigate(selected.url)
			panel.Run()
		}
	}
	return true
}

func newRoleWindow(title string, width, height uint) webview2.WebView {
	view := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus:     true,
		WindowOptions: webview2.WindowOptions{Title: title, Width: width, Height: height, Center: true},
	})
	if view != nil && view.Window() != nil {
		show := windows.NewLazySystemDLL("user32.dll").NewProc("ShowWindow")
		_, _, _ = show.Call(uintptr(view.Window()), windows.SW_RESTORE)
	}
	return view
}
