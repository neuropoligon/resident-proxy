package client

import (
	"net"
	"testing"

	"exitnode/internal/protocol"
)

func TestLANInvitationDoesNotUseVPS(t *testing.T) {
	lan := protocol.Invitation{Version: protocol.LANInvitationVersion, Address: "192.168.1.45:2085",
		Subnet: "192.168.1.0/24", KeyID: "test-key-id", Key: "test-secret"}
	cfg, err := InvitationConfig(lan)
	if err != nil || cfg.LAN != lan || cfg.TLS {
		t.Fatalf("unexpected LAN configuration: %v", err)
	}

	cases := map[string]protocol.Invitation{
		"public endpoint": {Version: 2, Address: "203.0.113.1:2085", Subnet: "203.0.113.0/24", KeyID: lan.KeyID, Key: lan.Key},
		"wrong subnet":    {Version: 2, Address: lan.Address, Subnet: "192.168.2.0/24", KeyID: lan.KeyID, Key: lan.Key},
		"host prefix":     {Version: 2, Address: lan.Address, Subnet: "192.168.1.45/24", KeyID: lan.KeyID, Key: lan.Key},
		"mixed transport": {Version: 2, Address: lan.Address, Subnet: lan.Subnet, KeyID: lan.KeyID, Key: lan.Key, Server: "relay.example:443"},
		"legacy LAN":      {Version: 1, Address: lan.Address, Subnet: lan.Subnet, KeyID: lan.KeyID, Key: lan.Key},
	}
	for name, invitation := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := InvitationConfig(invitation); err == nil {
				t.Fatal("accepted an invalid or ambiguous invitation")
			}
		})
	}
}

func TestLANPreludeUsesIdentifier(t *testing.T) {
	client, owner := net.Pipe()
	t.Cleanup(func() { client.Close(); owner.Close() })
	ch := make(chan error, 1)
	go func() {
		ch <- establishLAN(protocol.NewBufConn(client), "test-key-id")
	}()
	wire := protocol.NewBufConn(owner)
	var hello protocol.LANHello
	if err := protocol.ReadJSON(wire.R, &hello); err != nil {
		t.Fatal(err)
	}
	if hello != (protocol.LANHello{Version: protocol.LANInvitationVersion, KeyID: "test-key-id"}) {
		t.Fatalf("unexpected LAN hello: %+v", hello)
	}
	if err := protocol.WriteJSON(wire, protocol.Reply{Code: protocol.CodeNotAllowed}); err != nil {
		t.Fatal(err)
	}
	if err := <-ch; err == nil {
		t.Fatal("accepted a refusal")
	}
}
