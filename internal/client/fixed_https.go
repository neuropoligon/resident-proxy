package client

import (
	"context"
	"net"
	"sync"

	"exitnode/internal/protocol"
)

// GPT: Forward only the configured HTTPS destination and close both sides on shutdown.
func (m *Manager) ServeFixedHTTPS(ctx context.Context, listener net.Listener, cfg Config, domain string) error {
	ctx, cancel := context.WithCancel(ctx)
	stopListener := context.AfterFunc(ctx, func() { _ = listener.Close() })
	defer stopListener()
	var active sync.WaitGroup
	defer func() {
		cancel()
		_ = listener.Close()
		active.Wait()
	}()

	slots := make(chan struct{}, 8)
	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		select {
		case slots <- struct{}{}:
		default:
			_ = conn.Close()
			continue
		}
		active.Add(1)
		go func() {
			defer active.Done()
			defer func() { <-slots }()
			defer conn.Close()
			stopLocal := context.AfterFunc(ctx, func() { _ = conn.Close() })
			defer stopLocal()

			up, err := m.dialTarget(ctx, cfg, domain, 443)
			if err != nil {
				m.log.Printf("HTTPS route %s: %v", domain, err)
				return
			}
			stopUpstream := context.AfterFunc(ctx, func() { _ = up.Close() })
			defer stopUpstream()
			protocol.Join(conn, up)
		}()
	}
}
