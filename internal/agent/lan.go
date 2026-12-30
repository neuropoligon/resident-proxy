package agent

import (
	"bufio"
	"errors"
	"net"
	"net/netip"
	"strings"

	"exitnode/internal/protocol"
)

type lanListener struct {
	listener *net.TCPListener
	subnet   netip.Prefix
}

// GPT: Bind a standalone LAN agent to one assigned private IPv4; reconfigure while sharing is off.
func (a *Agent) SetLAN(value string) error {
	a.stateMu.Lock()
	defer a.stateMu.Unlock()
	if !a.cfg.LANOnly || a.enabled.Load() {
		return errors.New("lan_config_disabled")
	}
	value = strings.TrimSpace(value)
	address, err := protocol.ParseLANAddress(value)
	if err != nil {
		return errors.New("lan_invalid_address")
	}
	interfaces, err := protocol.LANInterfaces()
	if err != nil {
		return errors.New("lan_invalid_address")
	}
	var subnet netip.Prefix
	for _, iface := range interfaces {
		if iface.Addr() == address.Addr() {
			if subnet.IsValid() {
				return errors.New("lan_invalid_address")
			}
			subnet = iface.Masked()
		}
	}
	if !subnet.IsValid() {
		return errors.New("lan_invalid_address")
	}
	if a.lan != nil && a.lan.listener.Addr().String() == value && a.lan.subnet == subnet {
		return nil
	}
	listener, err := net.ListenTCP("tcp4", net.TCPAddrFromAddrPort(address))
	if err != nil {
		return errors.New("lan_bind_failed")
	}
	previous := a.lan
	next := &lanListener{listener: listener, subnet: subnet}
	a.lan = next
	if previous != nil {
		_ = previous.listener.Close()
	}
	a.log.Printf("LAN: %s, %s", listener.Addr(), subnet)
	go a.acceptLAN(next)
	return nil
}

func (a *Agent) closeLAN() {
	a.stateMu.Lock()
	defer a.stateMu.Unlock()
	if a.lan != nil {
		_ = a.lan.listener.Close()
		a.lan = nil
	}
}

// GPT: Refuse clients outside the bound subnet before admitting them to the common stream handler.
func (a *Agent) acceptLAN(lan *lanListener) {
	for {
		conn, err := lan.listener.AcceptTCP()
		if err != nil {
			a.stateMu.Lock()
			if a.lan == lan {
				a.lan = nil
			}
			a.stateMu.Unlock()
			_ = lan.listener.Close()
			return
		}
		remote := conn.RemoteAddr().(*net.TCPAddr).AddrPort().Addr().Unmap()
		if !remote.IsPrivate() || !lan.subnet.Contains(remote) {
			_ = conn.Close()
			continue
		}
		go a.handleConnection(conn, readLANRequest)
	}
}

// GPT: Only a non-secret key identifier precedes mutual TLS on the LAN.
func readLANRequest(reader *bufio.Reader) (protocol.OpenRequest, error) {
	var hello protocol.LANHello
	if err := protocol.ReadJSON(reader, &hello); err != nil {
		return protocol.OpenRequest{}, err
	}
	if hello.Version != protocol.LANInvitationVersion || !protocol.ValidLANKeyID(hello.KeyID) {
		return protocol.OpenRequest{}, errors.New("invalid LAN hello")
	}
	return protocol.OpenRequest{KeyID: hello.KeyID, Host: protocol.E2EHost}, nil
}

func (a *Agent) lanStatus() (address, subnet string) {
	a.stateMu.Lock()
	defer a.stateMu.Unlock()
	if a.lan == nil {
		return "", ""
	}
	return a.lan.listener.Addr().String(), a.lan.subnet.String()
}
