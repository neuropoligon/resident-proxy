package agent

import "testing"

func TestHumanBytes(t *testing.T) {
	for n, want := range map[uint64]string{
		1023: "1023 Б", 1024: "1.0 КБ", 1536: "1.5 КБ", 1 << 20: "1.0 МБ",
		1 << 30: "1.0 ГБ", 1 << 40: "1.0 ТБ", 1 << 50: "1.0 ПБ", 1 << 60: "1.0 ЭБ",
	} {
		if got := humanBytes(n); got != want {
			t.Errorf("humanBytes(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestTLSServerName(t *testing.T) {
	got, err := tlsServerName("proxy.example.com:8443", "")
	if err != nil || got != "proxy.example.com" {
		t.Fatalf("got %q, %v", got, err)
	}

	got, err = tlsServerName("203.0.113.10:8443", "proxy.example.com")
	if err != nil || got != "proxy.example.com" {
		t.Fatalf("override: got %q, %v", got, err)
	}

	if _, err := tlsServerName("без-порта", ""); err == nil {
		t.Fatal("адрес без порта должен давать ошибку")
	}
}
