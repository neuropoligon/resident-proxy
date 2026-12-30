package client

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"time"

	"exitnode/internal/protocol"
)

// GPT: Translate explicit transport data once for policy queries and proxy traffic.
func InvitationConfig(inv protocol.Invitation) (Config, error) {
	if inv.Version == protocol.LANInvitationVersion {
		if _, _, err := inv.LANEndpoint(); err != nil {
			return Config{}, err
		}
		return Config{Server: inv.Address, Key: inv.Key, LAN: inv}, nil
	}
	if inv.Version != 0 && inv.Version != 1 || inv.Address != "" || inv.Subnet != "" || inv.KeyID != "" ||
		inv.Server == "" || inv.Key == "" || len(inv.Key) > 255 {
		return Config{}, errors.New("invalid invitation")
	}
	return Config{Server: inv.Server, Key: inv.Key, TLS: true}, nil
}

// GPT: A LAN connection is confined to the offered subnet and has no relay fallback.
func dialLAN(ctx context.Context, inv protocol.Invitation) (net.Conn, error) {
	address, subnet, err := inv.LANEndpoint()
	if err != nil {
		return nil, err
	}
	interfaces, err := protocol.LANInterfaces()
	if err != nil {
		return nil, err
	}
	var source netip.Addr
	for _, iface := range interfaces {
		if iface.Masked() == subnet && iface.Addr() != address.Addr() {
			if source.IsValid() {
				return nil, errors.New("ambiguous LAN interface")
			}
			source = iface.Addr()
		}
	}
	if !source.IsValid() {
		return nil, errors.New("LAN owner is outside the local subnet")
	}
	dialer := net.Dialer{Timeout: 5 * time.Second, LocalAddr: &net.TCPAddr{IP: source.AsSlice()}}
	conn, err := dialer.DialContext(ctx, "tcp4", address.String())
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	bc := protocol.NewBufConn(conn)
	_ = conn.SetDeadline(time.Now().Add(8 * time.Second))
	if err := establishLAN(bc, inv.KeyID); err != nil {
		_ = conn.Close()
		return nil, err
	}
	_ = conn.SetDeadline(time.Time{})
	return bc, nil
}

func establishLAN(conn *protocol.BufConn, keyID string) error {
	if err := protocol.WriteJSON(conn, protocol.LANHello{Version: protocol.LANInvitationVersion, KeyID: keyID}); err != nil {
		return err
	}
	var reply protocol.Reply
	if err := protocol.ReadJSON(conn.R, &reply); err != nil {
		return err
	}
	if !reply.OK {
		return errors.New("LAN owner rejected the connection")
	}
	return nil
}
