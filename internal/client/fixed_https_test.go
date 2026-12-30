package client

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"testing"
	"time"

	"exitnode/internal/protocol"
	"exitnode/internal/secure"
)

func TestFixedHTTPSOnlyUsesUpstream(t *testing.T) {
	const domain, key = "selected.example", "fixed-https-test-key"
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	relay, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer relay.Close()
	upstreamAddr := relay.Addr().String()
	upstreamResult := make(chan error, 1)
	go func() {
		c, err := relay.Accept()
		if err == nil {
			// Once the one test stream is accepted, new connections cannot use this relay.
			_ = relay.Close()
			defer c.Close()
			if deadline, ok := ctx.Deadline(); ok {
				_ = c.SetDeadline(deadline)
			}
			err = serveFixedHTTPSTestPeer(ctx, c, key, domain)
		}
		upstreamResult <- err
	}()

	bridge, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer bridge.Close()
	m := NewManager(log.New(io.Discard, "", 0))
	bridgeResult := make(chan error, 1)
	go func() {
		bridgeResult <- m.ServeFixedHTTPS(ctx, bridge, Config{Server: upstreamAddr, Key: key}, domain)
	}()

	dialer := net.Dialer{}
	addr := bridge.Addr().String()
	c, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	deadline, _ := ctx.Deadline()
	_ = c.SetDeadline(deadline)
	if _, err := io.WriteString(c, "ping"); err != nil {
		t.Fatal(err)
	}
	reply := make([]byte, 4)
	if _, err := io.ReadFull(c, reply); err != nil || string(reply) != "pong" {
		t.Fatalf("bridge reply %q, error %v", reply, err)
	}
	if err := <-upstreamResult; err != nil {
		t.Fatal(err)
	}

	duringOutage, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer duringOutage.Close()
	_ = duringOutage.SetReadDeadline(deadline)
	if n, err := duringOutage.Read(reply); n != 0 || err == nil || ctx.Err() != nil {
		t.Fatalf("expected prompt connection closure during upstream loss, got %d, %v", n, err)
	}

	cancel()
	select {
	case err := <-bridgeResult:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("bridge did not stop on cancellation")
	}
}

// GPT: Provide one synthetic relay and inner TLS peer for the fixed-destination test.
func serveFixedHTTPSTestPeer(ctx context.Context, conn net.Conn, key, domain string) error {
	exchanges := []struct {
		wantBytes int
		reply     []byte
	}{
		{3, []byte{5, 2}},
		{3 + len("key") + len(keyHash(key)), []byte{1, 0}},
		{7 + len(protocol.E2EHost), []byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0}},
	}
	for _, exchange := range exchanges {
		if _, err := io.ReadFull(conn, make([]byte, exchange.wantBytes)); err != nil {
			return err
		}
		if _, err := conn.Write(exchange.reply); err != nil {
			return err
		}
	}
	tunnel, err := secure.Server(ctx, conn, key)
	if err != nil {
		return err
	}
	stream := bufio.NewReader(tunnel)
	var request protocol.E2EConnect
	if err := protocol.ReadJSON(stream, &request); err != nil {
		return err
	}
	if request.Host != domain || request.Port != 443 {
		return fmt.Errorf("unexpected upstream destination: %+v", request)
	}
	body := make([]byte, 4)
	if _, err := io.ReadFull(stream, body); err != nil {
		return err
	}
	if string(body) != "ping" {
		return fmt.Errorf("bridge changed the request payload: %q", body)
	}
	_, err = io.WriteString(tunnel, "pong")
	return err
}
