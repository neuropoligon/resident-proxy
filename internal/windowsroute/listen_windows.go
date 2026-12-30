package windowsroute

import (
	"context"
	"net"
	"syscall"

	"golang.org/x/sys/windows"
)

const (
	Loopback = "127.77.77.77"
	Address  = Loopback + ":443"
)

// GPT: Reserve the dedicated loopback socket exclusively for the fixed HTTPS bridge.
func Listen(ctx context.Context) (net.Listener, error) {
	return listenExclusive(ctx, Address)
}

// GPT: Do not let a second local process share either bridge's listening port.
func listenExclusive(ctx context.Context, address string) (net.Listener, error) {
	cfg := net.ListenConfig{Control: func(_, _ string, socket syscall.RawConn) error {
		var socketErr error
		if err := socket.Control(func(handle uintptr) {
			const exclusive = ^windows.SO_REUSEADDR
			socketErr = windows.SetsockoptInt(windows.Handle(handle), windows.SOL_SOCKET, exclusive, 1)
		}); err != nil {
			return err
		}
		return socketErr
	}}
	return cfg.Listen(ctx, "tcp4", address)
}
