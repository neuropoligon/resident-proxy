package windowsroute

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"exitnode/internal/routeprofile"
	"golang.org/x/sys/windows"
)

//go:embed firewall_guard.ps1
var firewallScript string

type FirewallState struct {
	Domain    string `json:"domain"`
	Effective bool   `json:"effective"`
}

type firewallRequest struct {
	Action    string   `json:"action"`
	Domain    string   `json:"domain,omitempty"`
	Addresses []string `json:"addresses,omitempty"`
}

func (h *SandboxHosts) InspectFirewall() (FirewallState, error) {
	return h.firewall(context.Background(), firewallRequest{Action: "inspect"})
}

func (h *SandboxHosts) InstallFirewall(ctx context.Context, domain string, addresses []string) error {
	state, err := h.firewall(ctx, firewallRequest{Action: "install", Domain: domain, Addresses: addresses})
	if err != nil {
		return err
	}
	if state.Domain != domain || !state.Effective {
		return errors.New("direct HTTPS firewall protection is not effective")
	}
	return nil
}

func (h *SandboxHosts) VerifyFirewall(ctx context.Context, domain string, addresses []string) bool {
	state, err := h.firewall(ctx, firewallRequest{Action: "verify", Domain: domain, Addresses: addresses})
	return err == nil && state.Domain == domain && state.Effective
}

func (h *SandboxHosts) RemoveFirewall(domain string) error {
	_, err := h.firewall(context.Background(), firewallRequest{Action: "remove", Domain: domain})
	return err
}

// GPT: Invoke only the embedded, typed firewall operation in the elevated Sandbox.
func (h *SandboxHosts) firewall(parent context.Context, req firewallRequest) (FirewallState, error) {
	var result FirewallState
	if req.Action != "inspect" && !routeprofile.ValidDomain(req.Domain) {
		return result, ErrHostConflict
	}
	output, err := runFirewall(parent, 12*time.Second, h.system, firewallScript, req)
	if err != nil {
		return result, fmt.Errorf("Windows Firewall %s: %w", req.Action, err)
	}
	if err := json.Unmarshal(output, &result); err != nil {
		return result, fmt.Errorf("decode Windows Firewall state: %w", err)
	}
	if result.Domain != "" && !routeprofile.ValidDomain(result.Domain) {
		return FirewallState{}, ErrHostConflict
	}
	return result, nil
}

// GPT: Send structured input to the embedded firewall operation without interpolating user input.
func runFirewall(parent context.Context, timeout time.Duration, system, script string, request any) ([]byte, error) {
	raw, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	path := filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.CommandContext(ctx, path, "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	cmd.Stdin = bytes.NewReader(raw)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("%w (%s)", err, strings.TrimSpace(string(output)))
	}
	return output, nil
}
