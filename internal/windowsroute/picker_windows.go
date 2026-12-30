package windowsroute

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	fileDialogClass = windows.GUID{Data1: 0xdc1c5a9c, Data2: 0xe88a, Data3: 0x4dde, Data4: [8]byte{0xa5, 0xa1, 0x60, 0xf8, 0x2a, 0x20, 0xae, 0xf7}}
	fileDialogIID   = windows.GUID{Data1: 0xd57c7288, Data2: 0xd4ad, Data3: 0x4768, Data4: [8]byte{0xbe, 0x02, 0x9d, 0x96, 0x95, 0x32, 0xd9, 0x60}}
	dialogCreate    = ole32.NewProc("CoCreateInstance")
	dialogFree      = ole32.NewProc("CoTaskMemFree")
	dialogUser32    = windows.NewLazySystemDLL("user32.dll")
	foreground      = dialogUser32.NewProc("GetForegroundWindow")
	windowProcess   = dialogUser32.NewProc("GetWindowThreadProcessId")
)

type fileDialog struct {
	vtable *struct {
		queryInterface, addRef, release                     uintptr
		show, setFileTypes, setFileTypeIndex                uintptr
		getFileTypeIndex, advise, unadvise                  uintptr
		setOptions, getOptions, setDefaultFolder, setFolder uintptr
		getFolder, getCurrentSelection, setFileName         uintptr
		getFileName, setTitle, setOKLabel, setFileNameLabel uintptr
		getResult                                           uintptr
	}
}

type shellItem struct {
	vtable *struct {
		queryInterface, addRef, release, bind, getParent, getDisplayName uintptr
	}
}

// GPT: Open the executable picker in the panel process under its original user token.
func (*ManagedApps) Pick(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := coInitializeEx.Call(0, 0x2|0x4)
	if int32(hr) < 0 {
		return "", fmt.Errorf("start file picker COM thread: 0x%08x", uint32(hr))
	}
	defer coUninitialize.Call()

	var dialog *fileDialog
	hr, _, _ = dialogCreate.Call(uintptr(unsafe.Pointer(&fileDialogClass)), 0, 1,
		uintptr(unsafe.Pointer(&fileDialogIID)), uintptr(unsafe.Pointer(&dialog)))
	if int32(hr) < 0 {
		return "", fmt.Errorf("open file picker: 0x%08x", uint32(hr))
	}
	self := uintptr(unsafe.Pointer(dialog))
	defer syscall.SyscallN(dialog.vtable.release, self)
	label, _ := windows.UTF16PtrFromString("Applications (*.exe)")
	extension, _ := windows.UTF16PtrFromString("*.exe")
	filter := struct{ name, pattern *uint16 }{label, extension}
	title, _ := windows.UTF16PtrFromString("Exitnode")
	const forceFileSystem = 0x40
	const noChangeDir = 0x8
	const pathMustExist = 0x800
	const fileMustExist = 0x1000
	if hr, _, _ := syscall.SyscallN(dialog.vtable.setOptions, self, forceFileSystem|noChangeDir|pathMustExist|fileMustExist); int32(hr) < 0 {
		return "", fmt.Errorf("set file picker options: 0x%08x", uint32(hr))
	}
	if hr, _, _ := syscall.SyscallN(dialog.vtable.setFileTypes, self, 1, uintptr(unsafe.Pointer(&filter))); int32(hr) < 0 {
		return "", fmt.Errorf("set executable filter: 0x%08x", uint32(hr))
	}
	if hr, _, _ := syscall.SyscallN(dialog.vtable.setTitle, self, uintptr(unsafe.Pointer(title))); int32(hr) < 0 {
		return "", fmt.Errorf("set file picker title: 0x%08x", uint32(hr))
	}

	owner, _, _ := foreground.Call()
	var ownerPID uint32
	_, _, _ = windowProcess.Call(owner, uintptr(unsafe.Pointer(&ownerPID)))
	if ownerPID != uint32(os.Getpid()) {
		owner = 0
	}
	hr, _, _ = syscall.SyscallN(dialog.vtable.show, self, owner)
	if uint32(hr) == 0x800704c7 {
		return "", nil
	}
	if int32(hr) < 0 {
		return "", fmt.Errorf("show file picker: 0x%08x", uint32(hr))
	}
	var selected *shellItem
	if hr, _, _ = syscall.SyscallN(dialog.vtable.getResult, self, uintptr(unsafe.Pointer(&selected))); int32(hr) < 0 {
		return "", fmt.Errorf("get selected application: 0x%08x", uint32(hr))
	}
	item := uintptr(unsafe.Pointer(selected))
	defer syscall.SyscallN(selected.vtable.release, item)
	var path *uint16
	if hr, _, _ = syscall.SyscallN(selected.vtable.getDisplayName, item, 0x80058000,
		uintptr(unsafe.Pointer(&path))); int32(hr) < 0 {
		return "", fmt.Errorf("get selected file path: 0x%08x", uint32(hr))
	}
	defer dialogFree.Call(uintptr(unsafe.Pointer(path)))
	return windows.UTF16PtrToString(path), nil
}
