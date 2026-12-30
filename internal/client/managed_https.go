package client

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"exitnode/internal/protocol"
)

// GPT: Route HTTPS by CONNECT authority. The selected hostname has no direct fallback.
func (m *Manager) ServeManagedHTTPS(ctx context.Context, listener net.Listener, cfg Config, domain string, resolveDirect func(context.Context, string, int) (string, error)) error {
	return m.ServeManagedHTTPSAuthenticated(ctx, listener, cfg, domain, "", resolveDirect)
}

const ManagedProxyUser = "exitnode"

func ManagedProxyAuthorization(password string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(ManagedProxyUser+":"+password))
}

// GPT: Restrict the local broker to clients given the separate local proxy password.
func (m *Manager) ServeManagedHTTPSAuthenticated(ctx context.Context, listener net.Listener, cfg Config, domain, password string, resolveDirect func(context.Context, string, int) (string, error)) error {
	expected := ManagedProxyAuthorization(password)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	dialer := net.Dialer{Timeout: 8 * time.Second}
	slots := make(chan struct{}, 64)
	srv := &http.Server{
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       5 * time.Second,
		MaxHeaderBytes:    8 << 10,
		BaseContext:       func(net.Listener) context.Context { return ctx },
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			host, ok := managedAuthority(r)
			if !ok {
				http.Error(w, "HTTPS CONNECT with a domain is required", http.StatusBadRequest)
				return
			}
			if password != "" && !validManagedProxyAuthorization(r.Header.Get("Proxy-Authorization"), expected) {
				w.Header().Set("Proxy-Authenticate", `Basic realm="Exitnode"`)
				http.Error(w, "local proxy credentials required", http.StatusProxyAuthRequired)
				return
			}
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			default:
				http.Error(w, "proxy connection limit reached", http.StatusServiceUnavailable)
				return
			}
			open, done := context.WithTimeout(r.Context(), 12*time.Second)
			var up net.Conn
			var err error
			if host == domain {
				up, err = m.dialTarget(open, cfg, host, 443)
			} else {
				var address string
				address, err = resolveDirect(open, host, 443)
				if err == nil {
					up, err = dialer.DialContext(open, "tcp", address)
				}
			}
			done()
			if err != nil {
				m.log.Printf("managed HTTPS %s: %v", host, err)
				http.Error(w, "destination unavailable", http.StatusBadGateway)
				return
			}
			defer up.Close()
			local, buffered, err := http.NewResponseController(w).Hijack()
			if err != nil {
				return
			}
			defer local.Close()
			stop := context.AfterFunc(ctx, func() {
				_ = local.Close()
				_ = up.Close()
			})
			defer stop()
			_ = local.SetDeadline(time.Time{})
			if _, err := buffered.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
				return
			}
			if err := buffered.Flush(); err != nil {
				return
			}
			protocol.Join(&protocol.BufConn{Conn: local, R: buffered.Reader}, up)
		}),
	}
	stop := context.AfterFunc(ctx, func() { _ = srv.Close() })
	defer stop()
	defer srv.Close()
	err := srv.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) && ctx.Err() != nil {
		return nil
	}
	return err
}

func validManagedProxyAuthorization(header, expected string) bool {
	scheme, encoded, _ := strings.Cut(header, " ")
	return strings.EqualFold(scheme, "Basic") &&
		subtle.ConstantTimeCompare([]byte(encoded), []byte(strings.TrimPrefix(expected, "Basic "))) == 1
}

// GPT: Reject raw IP destinations and require the same exact authority in both request fields.
func managedAuthority(r *http.Request) (string, bool) {
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil || port != "443" || r.Method != http.MethodConnect || !strings.EqualFold(r.RequestURI, r.Host) {
		return "", false
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	return host, protocol.ValidDomain(host)
}
