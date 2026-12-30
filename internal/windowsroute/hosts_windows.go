package windowsroute

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"exitnode/internal/routeprofile"
	"golang.org/x/sys/windows"
)

const marker = "# exitnode-route-windows-preview"

var (
	ErrHostConflict = errors.New("the selected host, loopback address, or preview marker is already in use")
	replaceFileW    = windows.NewLazySystemDLL("kernel32.dll").NewProc("ReplaceFileW")
)

type SandboxHosts struct {
	path   string
	system string
	lock   windows.Handle
}

type hostsEntry struct {
	domain     string
	first, end int
}

// GPT: Limit the privileged first release to the elevated Windows Sandbox account.
func OpenSandboxHosts() (*SandboxHosts, error) {
	system, lock, err := openSandboxLock(`Local\ExitnodeWindowsRoutePreview`)
	if err != nil {
		return nil, err
	}
	return &SandboxHosts{path: filepath.Join(system, "drivers", "etc", "hosts"), system: system, lock: lock}, nil
}

// GPT: Keep the dedicated privileged Windows route operations confined to Sandbox.
func openSandboxLock(mutexName string) (string, windows.Handle, error) {
	account, err := user.Current()
	if err != nil || !strings.EqualFold(filepath.Base(account.Username), "WDAGUtilityAccount") ||
		!windows.GetCurrentProcessToken().IsElevated() {
		return "", 0, errors.New("Windows route preview requires the elevated Windows Sandbox account")
	}
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return "", 0, err
	}
	name, _ := windows.UTF16PtrFromString(mutexName)
	lock, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		if lock != 0 {
			_ = windows.CloseHandle(lock)
		}
		return "", 0, err
	}
	return system, lock, nil
}

func (h *SandboxHosts) Close() {
	_ = windows.CloseHandle(h.lock)
}

func normalHost(host string) string {
	return strings.ToLower(strings.TrimSuffix(host, "."))
}

// GPT: Recognize only the exact record written by this application.
func scanHosts(raw []byte, domain string) (hostsEntry, error) {
	var entry hostsEntry
	offset := 0
	for line := range bytes.SplitSeq(raw, []byte{'\n'}) {
		end := offset + len(line)
		if end < len(raw) {
			end++
		}
		current := strings.TrimSuffix(string(line), "\r")
		literal, comment, _ := strings.Cut(strings.TrimPrefix(current, "\ufeff"), "#")
		fields := strings.Fields(literal)
		if strings.Contains(comment, strings.TrimPrefix(marker, "# ")) {
			if entry.domain != "" || len(fields) != 2 || !routeprofile.ValidDomain(fields[1]) {
				return hostsEntry{}, ErrHostConflict
			}
			want := Loopback + " " + fields[1] + " " + marker
			if current != want && current != want+"-join" {
				return hostsEntry{}, ErrHostConflict
			}
			entry = hostsEntry{domain: fields[1], first: offset, end: end}
			if current == want+"-join" && end == len(raw) && offset >= 2 && bytes.Equal(raw[offset-2:offset], []byte("\r\n")) {
				entry.first -= 2
			}
		}
		if domain != "" && len(fields) > 1 {
			if net.ParseIP(fields[0]).Equal(net.ParseIP(Loopback)) {
				return hostsEntry{}, ErrHostConflict
			}
			for _, alias := range fields[1:] {
				if normalHost(alias) == domain {
					return hostsEntry{}, ErrHostConflict
				}
			}
		}
		offset = end
	}
	return entry, nil
}

func (h *SandboxHosts) read() ([]byte, error) {
	name, err := windows.UTF16PtrFromString(h.path)
	if err != nil {
		return nil, err
	}
	flags, err := windows.GetFileAttributes(name)
	if err != nil {
		return nil, err
	}
	if flags&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return nil, errors.New("the hosts file is a reparse point")
	}
	file, err := os.Stat(h.path)
	if err != nil {
		return nil, err
	}
	if !file.Mode().IsRegular() || file.Size() > 1<<20 {
		return nil, errors.New("the hosts file is not a small regular file")
	}
	return os.ReadFile(h.path)
}

func (h *SandboxHosts) Selected() (string, error) {
	raw, err := h.read()
	if err != nil {
		return "", err
	}
	entry, err := scanHosts(raw, "")
	return entry.domain, err
}

// GPT: Add one exact mapping only after refusing ambiguous hosts data and collisions.
func (h *SandboxHosts) Apply(domain string) error {
	if !routeprofile.ValidDomain(domain) {
		return ErrHostConflict
	}
	raw, err := h.read()
	if err != nil {
		return err
	}
	if entry, err := scanHosts(raw, domain); err != nil || entry.domain != "" {
		return ErrHostConflict
	}
	var line string
	if len(raw) != 0 && raw[len(raw)-1] != '\n' {
		line = "\r\n" + Loopback + " " + domain + " " + marker + "-join\r\n"
	} else {
		line = Loopback + " " + domain + " " + marker + "\r\n"
	}
	return h.replace(raw, append(bytes.Clone(raw), line...))
}

// GPT: Delete only the owned mapping, preserving unrelated edits to hosts.
func (h *SandboxHosts) Remove(domain string) error {
	raw, err := h.read()
	if err != nil {
		return err
	}
	entry, err := scanHosts(raw, "")
	if err != nil || entry.domain != domain || domain == "" {
		return ErrHostConflict
	}
	remaining := append(bytes.Clone(raw[:entry.first]), raw[entry.end:]...)
	return h.replace(raw, remaining)
}

// GPT: Preserve hosts ACLs and keep the original recoverable if the Windows replacement fails.
func (h *SandboxHosts) replace(old, updated []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(h.path), ".exitnode-hosts-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(updated); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	latest, err := h.read()
	if err != nil {
		return err
	}
	if !bytes.Equal(latest, old) {
		return errors.New("hosts changed during the route update")
	}
	backupPath := tmp.Name() + ".previous"
	path, _ := windows.UTF16PtrFromString(h.path)
	replacement, _ := windows.UTF16PtrFromString(tmp.Name())
	backup, _ := windows.UTF16PtrFromString(backupPath)
	ok, _, callErr := replaceFileW.Call(uintptr(unsafe.Pointer(path)), uintptr(unsafe.Pointer(replacement)), uintptr(unsafe.Pointer(backup)), 0, 0, 0)
	if ok == 0 {
		if _, err := os.Stat(h.path); errors.Is(err, os.ErrNotExist) {
			if err := os.Rename(backupPath, h.path); err != nil {
				return fmt.Errorf("replace hosts: %w; original recovery: %v", callErr, err)
			}
		}
		return os.NewSyscallError("ReplaceFileW", callErr)
	}
	_ = os.Remove(backupPath)
	return nil
}

// GPT: Refresh only the Windows DNS resolver cache after a committed hosts edit.
func (h *SandboxHosts) Flush() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(h.system, "ipconfig.exe"), "/flushdns")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	return cmd.Run()
}
