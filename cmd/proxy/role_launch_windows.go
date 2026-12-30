//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	ownerPanel  = "http://127.0.0.1:17890"
	clientPanel = "http://127.0.0.1:17893"
)

var roleHTTP = &http.Client{
	Timeout:       1200 * time.Millisecond,
	Transport:     &http.Transport{DisableKeepAlives: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type roleAPI struct {
	Version   string `json:"version"`
	Name      string `json:"name"`
	Platform  string `json:"platform"`
	Connected *bool  `json:"connected"`
	Running   *bool  `json:"running"`
	LANOnly   bool   `json:"lan_only"`
}

// GPT: Reuse live panels before starting a role, so selecting it does not duplicate a node.
func chooseRole(role, raw string) roleOpen {
	var origin, title, port string
	switch role {
	case "owner", "owner-lan":
		origin, title, port = ownerPanel, "Узел выхода", "17890"
	case "client":
		origin, title, port = clientPanel, "Клиент — Узел выхода", "17893"
	default:
		return roleOpen{status: "launch_error"}
	}
	occupied, state := runningRole(origin, port)
	if occupied {
		if role == "owner-lan" && state.Version != "" && !state.LANOnly {
			return roleOpen{status: "lan_close_owner"}
		}
		if state.Version == "" ||
			role != "client" && (state.Name == "" || state.Connected == nil) ||
			role == "client" && (state.Platform != "windows" || state.Running == nil) {
			return roleOpen{status: "port_in_use"}
		}
		if role == "client" {
			launcher, err := existingClientURL()
			if err != nil {
				return roleOpen{status: "client_in_tray"}
			}
			return roleOpen{url: launcher, title: title}
		}
		return roleOpen{url: origin + "/", title: title}
	}

	exe, err := os.Executable()
	if err != nil {
		return roleOpen{status: "launch_error"}
	}
	args := []string{"client"}
	if role == "owner-lan" {
		args = []string{"agent", "-lan-only", "-start-disabled"}
	} else if role == "owner" {
		path, status := volunteerConfig(raw)
		if status != "" {
			return roleOpen{status: status}
		}
		args = []string{"agent", "-config", path, "-start-disabled"}
	}
	child := exec.Command(exe, args...)
	if err := child.Start(); err != nil {
		return roleOpen{status: "launch_error"}
	}
	_ = child.Process.Release()
	return roleOpen{}
}

func runningRole(origin, port string) (bool, roleAPI) {
	var state roleAPI
	socket, err := net.DialTimeout("tcp4", net.JoinHostPort("127.0.0.1", port), 300*time.Millisecond)
	if err != nil {
		return false, state
	}
	_ = socket.Close()
	response, err := roleHTTP.Get(origin + "/api/state")
	if err != nil {
		return true, state
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK ||
		json.NewDecoder(io.LimitReader(response.Body, 256<<10)).Decode(&state) != nil {
		return true, roleAPI{}
	}
	return true, state
}

var launcherPattern = regexp.MustCompile(`^<!doctype html><meta charset="utf-8"><script>location\.replace\("http://127\.0\.0\.1:17893/#exitnode-route=([a-f0-9]{64})"\)</script>$`)

// GPT: Check the private launcher token against the live client before opening its panel.
func existingClientURL() (string, error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	root = filepath.Join(root, "exitnode")
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "exitnode-panel-") {
			continue
		}
		path := filepath.Join(root, entry.Name(), "client.html")
		file, err := os.Open(path)
		if err != nil {
			continue
		}
		content, err := io.ReadAll(io.LimitReader(file, 2048))
		_ = file.Close()
		if err != nil {
			continue
		}
		match := launcherPattern.FindSubmatch(content)
		if len(match) != 2 {
			continue
		}
		token := string(match[1])
		request, _ := http.NewRequest(http.MethodGet, clientPanel+"/api/system-route", nil)
		request.Header.Set("X-Exitnode-Route-Token", token)
		response, err := roleHTTP.Do(request)
		if err == nil {
			_ = response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return clientPanel + "/#exitnode-route=" + token, nil
			}
		}
	}
	return "", errors.New("no active client launcher for this account")
}

type volunteerInvite struct {
	Version     int    `json:"version"`
	Relay       string `json:"relay"`
	Token       string `json:"token"`
	Name        string `json:"name"`
	PublicSocks string `json:"public_socks"`
}

// GPT: Save the initial volunteer invitation privately and only when a configuration does not already exist.
func volunteerConfig(raw string) (string, string) {
	root, err := os.UserCacheDir()
	if err != nil {
		return "", "launch_error"
	}
	root = filepath.Join(root, "exitnode")
	path := filepath.Join(root, "agent.json")
	info, err := os.Stat(path)
	if err == nil && info.Mode().IsRegular() {
		return path, ""
	}
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		return "", "launch_error"
	}
	if raw == "" {
		return "", "invite_needed"
	}
	var invite volunteerInvite
	if len(raw) > 8192 || json.Unmarshal([]byte(raw), &invite) != nil || invite.Version != 1 ||
		!roleHostPort(invite.Relay) || invite.Token == "" || len(invite.Token) > 1024 ||
		(invite.PublicSocks != "" && !roleHostPort(invite.PublicSocks)) {
		return "", "invalid_invite"
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", "launch_error"
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", "launch_error"
	}
	err = json.NewEncoder(file).Encode(invite)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		_ = os.Remove(path)
		return "", "launch_error"
	}
	return path, ""
}

func roleHostPort(address string) bool {
	host, port, err := net.SplitHostPort(address)
	n, numberErr := strconv.Atoi(port)
	return err == nil && numberErr == nil && host != "" && n >= 1 && n <= 65535
}
