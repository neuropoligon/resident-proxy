package windowsroute

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSandboxHostsPreserveUnrelatedEntries(t *testing.T) {
	const domain = "selected.example"
	for _, original := range []string{"", "127.0.0.1 localhost", "127.0.0.1 localhost\r\n"} {
		path := filepath.Join(t.TempDir(), "hosts")
		if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
			t.Fatal(err)
		}
		hosts := SandboxHosts{path: path}
		if err := hosts.Apply(domain); err != nil {
			t.Fatal(err)
		}
		if got, err := hosts.Selected(); err != nil || got != domain {
			t.Fatalf("retained mapping = %q, error = %v", got, err)
		}
		if err := hosts.Apply(domain); !errors.Is(err, ErrHostConflict) {
			t.Fatalf("duplicate route error = %v", err)
		}
		if err := hosts.Remove(domain); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != original {
			t.Fatalf("restored bytes = %q, error = %v", got, err)
		}
	}

	path := filepath.Join(t.TempDir(), "hosts")
	if err := os.WriteFile(path, []byte("127.0.0.1 localhost\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	hosts := SandboxHosts{path: path}
	if err := hosts.Apply(domain); err != nil {
		t.Fatal(err)
	}
	active, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(active, []byte("192.0.2.2 later.example\r\n")...), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := hosts.Remove(domain); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "127.0.0.1 localhost\r\n192.0.2.2 later.example\r\n" {
		t.Fatalf("unrelated entry missing: %q, error = %v", got, err)
	}
}

func TestSandboxHostsRefuseExistingAliases(t *testing.T) {
	const domain = "selected.example"
	for _, entry := range []string{
		"192.0.2.3 idle.example SELECTED.EXAMPLE. # existing alias",
		"127.77.77.77 a-different.example",
		"192.0.2.3 arbitrary.example # exitnode-route-windows-preview",
	} {
		if _, err := scanHosts([]byte(entry), domain); !errors.Is(err, ErrHostConflict) {
			t.Errorf("entry %q was accepted: %v", entry, err)
		}
	}
}
