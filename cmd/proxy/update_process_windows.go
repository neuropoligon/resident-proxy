//go:build windows

package main

import (
	"crypto/sha256"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const updateWorkerName = "helper.exe"

func updatePaths() (installed, root string, err error) {
	local, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return "", "", err
	}
	return filepath.Join(local, "Programs", "Exitnode", "Exitnode.exe"), filepath.Join(local, "exitnode", "updates"), nil
}

func sameWindowsPath(left, right string) bool {
	return strings.EqualFold(filepath.Clean(left), filepath.Clean(right))
}

func updateLockName(root string) *uint16 {
	hash := sha256.Sum256([]byte(strings.ToLower(root)))
	name := "Local\\ExitnodeUpdate-" + strconv.FormatUint(uint64(hash[0])<<24|uint64(hash[1])<<16|uint64(hash[2])<<8|uint64(hash[3]), 16)
	return windows.StringToUTF16Ptr(name)
}

func openUpdateLock(root string) (windows.Handle, error) {
	lock, err := windows.CreateMutex(nil, false, updateLockName(root))
	if err != nil {
		if lock != 0 {
			_ = windows.CloseHandle(lock)
		}
		return 0, err
	}
	if err := windows.SetHandleInformation(lock, windows.HANDLE_FLAG_INHERIT, windows.HANDLE_FLAG_INHERIT); err != nil {
		_ = windows.CloseHandle(lock)
		return 0, err
	}
	return lock, nil
}

func updateLocked(root string) bool {
	lock, err := windows.OpenMutex(windows.SYNCHRONIZE, false, updateLockName(root))
	if err == nil {
		_ = windows.CloseHandle(lock)
		return true
	}
	return !errors.Is(err, windows.ERROR_FILE_NOT_FOUND)
}

func imagePath(handle windows.Handle) (string, error) {
	buffer := make([]uint16, 32768)
	size := uint32(len(buffer))
	if err := windows.QueryFullProcessImageName(handle, 0, &buffer[0], &size); err != nil {
		return "", err
	}
	return windows.UTF16ToString(buffer[:size]), nil
}

// GPT: Defer updating while another role or chooser is still running from this installation.
func installedAppInUse(path string, except uint32) bool {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return true
	}
	defer windows.CloseHandle(snap)
	var item windows.ProcessEntry32
	item.Size = uint32(unsafe.Sizeof(item))
	for err = windows.Process32First(snap, &item); err == nil; err = windows.Process32Next(snap, &item) {
		if item.ProcessID == except || !strings.EqualFold(windows.UTF16ToString(item.ExeFile[:]), filepath.Base(path)) {
			continue
		}
		process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, item.ProcessID)
		if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
			continue
		}
		if err != nil {
			return true
		}
		exe, err := imagePath(process)
		_ = windows.CloseHandle(process)
		if err != nil || sameWindowsPath(exe, path) {
			return true
		}
	}
	return !errors.Is(err, windows.ERROR_NO_MORE_FILES)
}

func updateEvent() (windows.Handle, error) {
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return 0, err
	}
	if err := windows.SetHandleInformation(event, windows.HANDLE_FLAG_INHERIT, windows.HANDLE_FLAG_INHERIT); err != nil {
		_ = windows.CloseHandle(event)
		return 0, err
	}
	return event, nil
}

func waitUpdateObject(handle windows.Handle, milliseconds uint32) bool {
	result, err := windows.WaitForSingleObject(handle, milliseconds)
	return err == nil && result == windows.WAIT_OBJECT_0
}

func waitUpdateReady(cmd *exec.Cmd, ready windows.Handle, milliseconds uint32) bool {
	process, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(cmd.Process.Pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(process)
	result, err := windows.WaitForMultipleObjects([]windows.Handle{ready, process}, false, milliseconds)
	return err == nil && result == windows.WAIT_OBJECT_0 && !waitUpdateObject(process, 0)
}

func updateHandleArg(h windows.Handle) string { return strconv.FormatUint(uint64(h), 10) }

func parseUpdateHandle(s string) windows.Handle {
	n, _ := strconv.ParseUint(s, 10, 64)
	if n == 0 || n >= uint64(^uintptr(0))-1 {
		return 0
	}
	return windows.Handle(n)
}

func inheritUpdateHandles(cmd *exec.Cmd, handles ...windows.Handle) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	for _, h := range handles {
		cmd.SysProcAttr.AdditionalInheritedHandles = append(cmd.SysProcAttr.AdditionalInheritedHandles, syscall.Handle(h))
	}
}

// GPT: Report a failed recovery even when the chooser cannot start.
func notifyUpdateFailure() {
	user32 := windows.NewLazySystemDLL("user32.dll")
	message := windows.StringToUTF16Ptr("\u041d\u0435 \u0443\u0434\u0430\u043b\u043e\u0441\u044c \u0432\u043e\u0441\u0441\u0442\u0430\u043d\u043e\u0432\u0438\u0442\u044c Exitnode. \u0417\u0430\u043f\u0443\u0441\u0442\u0438\u0442\u0435 \u0443\u0441\u0442\u0430\u043d\u043e\u0432\u0449\u0438\u043a \u0440\u0443\u0447\u043d\u0443\u044e.\r\n%LOCALAPPDATA%\\exitnode\\updates\\last-update.log")
	prompt := windows.StringToUTF16Ptr("Exitnode")
	_, _, _ = user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(message)), uintptr(unsafe.Pointer(prompt)), 0x10)
}

func currentInstalledExe() (string, bool) {
	installed, _, err := updatePaths()
	if err != nil {
		return "", false
	}
	exe, err := os.Executable()
	return installed, err == nil && sameWindowsPath(exe, installed)
}
