package windowsroute

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

//go:embed firewall_apps.ps1
var managedAppsScript string

const ManagedProxyAddress = "127.0.0.1:17894"

type ManagedApps struct {
	system string
	lock   windows.Handle
	sid    string
}

type managedAppsRequest struct {
	Action   string   `json:"action"`
	SID      string   `json:"sid,omitempty"`
	Programs []string `json:"programs,omitempty"`
}

// GPT: Protect activation and explicit cleanup with a separate Sandbox-only lock.
func OpenManagedApps() (*ManagedApps, error) {
	system, lock, err := openSandboxLock("Local\\ExitnodeWindowsManagedApps")
	if err != nil {
		return nil, err
	}
	return &ManagedApps{system: system, lock: lock}, nil
}

// GPT: Open per-account firewall management with an ordinary Windows token.
func OpenCurrentUserApps() (*ManagedApps, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	sid := user.User.Sid.String()
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, err
	}
	name, err := windows.UTF16PtrFromString("Local\\ExitnodeManagedApps-" + sid)
	if err != nil {
		return nil, err
	}
	lock, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		if lock != 0 {
			_ = windows.CloseHandle(lock)
		}
		return nil, err
	}
	return &ManagedApps{system: system, lock: lock, sid: sid}, nil
}

func (m *ManagedApps) Close() {
	_ = windows.CloseHandle(m.lock)
}

func (m *ManagedApps) Listen(ctx context.Context) (net.Listener, error) {
	return listenExclusive(ctx, ManagedProxyAddress)
}

// GPT: Install per-executable rules only for explicit local files.
func (m *ManagedApps) Install(ctx context.Context, programs []string) error {
	if len(programs) < 1 || len(programs) > 8 {
		return errors.New("select one to eight Windows executables")
	}
	paths := make([]string, len(programs))
	seen := make(map[string]bool, len(programs))
	for i, program := range programs {
		path, err := ValidateProgram(program)
		if err != nil {
			return err
		}
		key := strings.ToLower(path)
		if seen[key] {
			return errors.New("select distinct executable files")
		}
		seen[key] = true
		paths[i] = path
	}
	return m.mutate(ctx, managedAppsRequest{Action: "install", Programs: paths})
}

// GPT: Leave the installed rules in place after an unexpected shutdown.
func (m *ManagedApps) Remove(ctx context.Context) error {
	return m.mutate(ctx, managedAppsRequest{Action: "remove"})
}

// GPT: Only firewall mutations request elevation. The GUI and policy reads keep their original token.
func (m *ManagedApps) mutate(ctx context.Context, request managedAppsRequest) error {
	request.SID = m.sid
	if m.sid != "" && !windows.GetCurrentProcessToken().IsElevated() {
		return elevateFirewall(ctx, m.system, request)
	}
	_, err := runFirewall(ctx, 25*time.Second, m.system, managedAppsScript, request)
	return err
}

// GPT: Resolve paths before sending them to the Windows firewall.
func ValidateProgram(program string) (string, error) {
	if !filepath.IsAbs(program) {
		return "", errors.New("each managed application must use an absolute path")
	}
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	self, err = filepath.EvalSymlinks(self)
	if err != nil {
		return "", err
	}
	path, err := filepath.EvalSymlinks(filepath.Clean(program))
	if err != nil {
		return "", err
	}
	if len(filepath.VolumeName(path)) != 2 || strings.ContainsAny(path, "%*?") ||
		!strings.EqualFold(filepath.Ext(path), ".exe") || strings.EqualFold(path, self) {
		return "", errors.New("select a local executable other than the proxy")
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("select a regular executable file")
	}
	return path, nil
}

type ManagedAppState struct {
	Programs  []string `json:"programs"`
	Effective bool     `json:"effective"`
}

func (m *ManagedApps) Inspect(ctx context.Context) (ManagedAppState, error) {
	return m.state(ctx, managedAppsRequest{Action: "inspect"})
}

func (m *ManagedApps) Verify(ctx context.Context, programs []string) bool {
	state, err := m.state(ctx, managedAppsRequest{Action: "verify", Programs: programs})
	return err == nil && state.Effective
}

func (m *ManagedApps) state(ctx context.Context, request managedAppsRequest) (ManagedAppState, error) {
	var state ManagedAppState
	request.SID = m.sid
	out, err := runFirewall(ctx, 12*time.Second, m.system, managedAppsScript, request)
	if err != nil {
		return state, err
	}
	return state, json.Unmarshal(out, &state)
}
