package egress

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Settings struct {
	Mode string    `json:"mode"`
	VPN  VPNConfig `json:"vpn"`
}

func Load(path string) (string, error) {
	settings, err := LoadSettings(path, VPNConfig{})
	return settings.Mode, err
}

// GPT: Read the saved policy first and use launch options only for legacy settings.
func LoadSettings(path string, defaults VPNConfig) (Settings, error) {
	data, err := os.ReadFile(path)
	switch {
	case path == "" || errors.Is(err, os.ErrNotExist):
		return Settings{Mode: System, VPN: defaults}, defaults.Validate()
	case err != nil:
		return Settings{}, err
	}
	if !strings.HasPrefix(strings.TrimSpace(string(data)), "{") {
		mode, err := readMode(string(data))
		if err != nil {
			return Settings{}, err
		}
		return Settings{Mode: mode, VPN: defaults}, defaults.Validate()
	}
	var settings Settings
	if err := json.Unmarshal(data, &settings); err != nil {
		return Settings{}, err
	}
	if !validMode(settings.Mode) {
		return Settings{}, errors.New("invalid saved egress mode")
	}
	return settings, settings.VPN.Validate()
}

func Save(path, mode string) error {
	return SaveSettings(path, Settings{Mode: mode})
}

// GPT: Save the complete Linux policy in one atomic write; keep the existing Windows format.
func SaveSettings(path string, settings Settings) error {
	if !validMode(settings.Mode) || settings.Mode == VPN && !Supported() || settings.Mode == Direct && !DirectSupported() {
		return errors.New("egress mode is unavailable")
	}
	if err := settings.VPN.Validate(); err != nil {
		return err
	}
	data := []byte(settings.Mode)
	if runtime.GOOS == "linux" {
		var err error
		data, err = json.Marshal(settings)
		if err != nil {
			return err
		}
	}
	if path == "" {
		return errors.New("egress settings storage is unavailable")
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".egress-mode-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
