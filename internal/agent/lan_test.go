package agent

import (
	"io"
	"log"
	"net"
	"testing"
)

func TestLANListenerFailure(t *testing.T) {
	for _, replaced := range []bool{false, true} {
		l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		lan := &lanListener{listener: l}
		a := &Agent{cfg: Config{LANOnly: true}, lan: lan, log: log.New(io.Discard, "", 0)}
		if replaced {
			a.lan = &lanListener{}
		}
		a.SetEnabled(true)
		flow := testAgentStream(t, a, "first")
		peer := testAttachTarget(t, a, flow)
		if err := l.Close(); err != nil {
			t.Fatal(err)
		}
		a.acceptLAN(lan)
		if replaced {
			if !a.enabled.Load() || a.lan == nil || flow.ctx.Err() != nil {
				t.Fatal("old listener stopped its replacement")
			}
			continue
		}
		if a.enabled.Load() || a.lan != nil || flow.ctx.Err() == nil {
			t.Fatal("failed listener left sharing active")
		}
		if _, err := peer.Read(make([]byte, 1)); err != io.EOF {
			t.Fatalf("target not closed: %v", err)
		}
		if err := a.SetLAN(""); err == nil || err.Error() != "lan_invalid_address" {
			t.Fatalf("cannot configure LAN after failure: %v", err)
		}
	}
}
