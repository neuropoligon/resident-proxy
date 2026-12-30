package windowsroute

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	ErrElevationCanceled = errors.New("firewall elevation canceled")
	shellExecuteEx       = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")
	ole32                = windows.NewLazySystemDLL("ole32.dll")
	coInitializeEx       = ole32.NewProc("CoInitializeEx")
	coUninitialize       = ole32.NewProc("CoUninitialize")
)

type shellExecuteInfo struct {
	size, mask uint32
	window     windows.Handle
	verb       *uint16
	file       *uint16
	parameters *uint16
	directory  *uint16
	show       int32
	instance   windows.Handle
	idList     uintptr
	class      *uint16
	classKey   windows.Handle
	hotKey     uint32
	icon       windows.Handle
	process    windows.Handle
}

// GPT: Elevate the trusted system executable with fixed code and encoded operation data.
func elevateFirewall(ctx context.Context, system string, req managedAppsRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if req.SID == "" || (req.Action != "install" && req.Action != "remove") {
		return errors.New("invalid elevated firewall operation")
	}
	raw, err := json.Marshal(req)
	if err != nil {
		return err
	}
	script := elevatedFirewallBootstrap + "\n$spec = [Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('" +
		base64.StdEncoding.EncodeToString(raw) + "')) | ConvertFrom-Json\n" + managedAppsScript
	u := utf16.Encode([]rune(script))
	data := make([]byte, 2*len(u))
	for i, code := range u {
		binary.LittleEndian.PutUint16(data[i*2:], code)
	}
	params := "-NoLogo -NoProfile -NonInteractive -EncodedCommand " + base64.StdEncoding.EncodeToString(data)
	if len(params) > 30000 {
		return errors.New("selected application paths exceed the firewall request size")
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, err := windows.UTF16PtrFromString(filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"))
	if err != nil {
		return err
	}
	dir, _ := windows.UTF16PtrFromString(system)
	arguments, _ := windows.UTF16PtrFromString(params)
	execute := shellExecuteInfo{
		mask: 0x40 | 0x100, // SEE_MASK_NOCLOSEPROCESS | SEE_MASK_NOASYNC
		verb: verb, file: file, parameters: arguments, directory: dir, show: 0,
	}
	execute.size = uint32(unsafe.Sizeof(execute))

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := coInitializeEx.Call(0, 0x2|0x4) // STA without OLE1 DDE.
	if int32(hr) >= 0 {
		defer coUninitialize.Call()
	}
	ok, _, callErr := shellExecuteEx.Call(uintptr(unsafe.Pointer(&execute)))
	if ok == 0 {
		if errors.Is(callErr, windows.ERROR_CANCELLED) {
			return ErrElevationCanceled
		}
		return fmt.Errorf("request firewall elevation: %w", callErr)
	}
	if execute.process == 0 {
		return errors.New("elevated firewall process handle is missing")
	}
	defer windows.CloseHandle(execute.process)
	// Hold the caller's action lock until the elevated operation actually finishes.
	if _, err := windows.WaitForSingleObject(execute.process, windows.INFINITE); err != nil {
		return err
	}
	var status uint32
	if err := windows.GetExitCodeProcess(execute.process, &status); err != nil {
		return err
	}
	if status != 0 {
		return fmt.Errorf("elevated firewall operation returned %d", status)
	}
	return nil
}

const elevatedFirewallBootstrap = `
$ErrorActionPreference = 'Stop'
$PSModuleAutoLoadingPreference = 'None'
$root = [Environment]::SystemDirectory
$env:PATH = "$root;$root\Wbem;$PSHOME"
$env:PSModulePath = "$PSHOME\Modules"
foreach ($name in @('Microsoft.PowerShell.Utility','NetSecurity')) {
    Import-Module "$PSHOME\Modules\$name\$name.psd1" -ErrorAction Stop
}
`
