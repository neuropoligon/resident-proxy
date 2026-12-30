package client

import (
	"context"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"
)

// GPT: With the relay unavailable, the selected hostname never reaches the direct resolver.
func TestManagedHTTPSDoesNotFallBack(t *testing.T) {
	control := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "control")
	}))
	defer control.Close()
	closedRelay, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	relay := closedRelay.Addr().String()
	_ = closedRelay.Close()
	broker, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	var directHosts []string
	mgr := NewManager(log.New(io.Discard, "", 0))
	finished := make(chan error, 1)
	go func() {
		finished <- mgr.ServeManagedHTTPS(ctx, broker, Config{Server: relay, TLS: true}, "selected.example",
			func(ctx context.Context, host string, port int) (string, error) {
				mu.Lock()
				directHosts = append(directHosts, host)
				mu.Unlock()
				return control.Listener.Addr().String(), nil
			})
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-finished:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(time.Second):
			t.Error("proxy did not stop")
		}
	})
	transport := control.Client().Transport.(*http.Transport).Clone()
	transport.Proxy = http.ProxyURL(&url.URL{Scheme: "http", Host: broker.Addr().String()})
	defer transport.CloseIdleConnections()
	proxied := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	if response, err := proxied.Get("https://selected.example/"); err == nil {
		_ = response.Body.Close()
		t.Fatal("selected hostname unexpectedly succeeded")
	}
	for _, target := range []string{"https://192.0.2.1/", "https://other.example:8443/"} {
		if response, err := proxied.Get(target); err == nil {
			_ = response.Body.Close()
			t.Fatalf("unsupported CONNECT reached %s", target)
		}
	}

	// Preserve TLS verification of the controlled origin while selecting it by hostname.
	transport.TLSClientConfig.ServerName = "example.com"
	response, err := proxied.Get("https://control.example/")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	text, err := io.ReadAll(response.Body)
	if err != nil || string(text) != "control" || response.StatusCode != http.StatusOK {
		t.Fatalf("unexpected control response: %q %v", text, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(directHosts) != 1 || directHosts[0] != "control.example" {
		t.Fatalf("unexpected direct route calls: %v", directHosts)
	}
}
