package clientui

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"time"

	"exitnode/internal/client"
	"exitnode/internal/protocol"
	"exitnode/internal/windowsroute"
)

func windowsDNSMatches(parent context.Context, domain string) bool {
	ctx, cancel := context.WithTimeout(parent, 4*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, domain)
	return err == nil && len(ips) == 1 && ips[0].IP.Equal(net.ParseIP(windowsroute.Loopback))
}

// #GPT: Match the agent's daily and monthly limits. Zero means unlimited.
func quotaExhausted(p *invitePolicyView) bool {
	return p != nil && ((p.DayBytes > 0 && p.DayUsed >= p.DayBytes) ||
		(p.MonthBytes > 0 && p.MonthUsed >= p.MonthBytes))
}

// #GPT: Avoid reporting an exhausted route as ready on startup or a manual check.
func (r *windowsRoute) probe(parent context.Context, run *windowsRouteRun) {
	if quotaExhausted(r.status().Policy) {
		r.setResult("blocked", "failed")
		return
	}
	if len(run.programs) != 0 {
		r.probeManaged(parent, run.domain, run.password)
		return
	}
	ctx, cancel := context.WithTimeout(parent, 6*time.Second)
	defer cancel()
	if !windowsDNSMatches(ctx, run.domain) {
		r.setResult("failed", "failed")
		return
	}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "tcp4", windowsroute.Address)
		},
		DisableKeepAlives: true,
	}
	httpClient := &http.Client{
		Transport: transport,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, "https://"+run.domain+"/", nil)
	if err == nil {
		var resp *http.Response
		resp, err = httpClient.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			r.setResult("ready", "ok")
			return
		}
	}
	r.log.Printf("Windows route verify %s: %v", run.domain, err)
	r.setResult("blocked", "failed")
}

// GPT: Verify CONNECT and the selected site's TLS identity without depending on its root page.
func (r *windowsRoute) probeManaged(parent context.Context, domain, password string) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	if err := managedHandshake(ctx, domain, password); err != nil {
		r.log.Printf("Managed Windows route verify %s: %v", domain, err)
		r.setResult("blocked", "failed")
		return
	}
	r.setResult("ready", "ok")
}

func managedHandshake(ctx context.Context, domain, password string) error {
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp4", windowsroute.ManagedProxyAddress)
	if err != nil {
		return err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	authority := net.JoinHostPort(domain, "443")
	request := &http.Request{
		Method: http.MethodConnect, URL: &url.URL{Host: authority}, Host: authority, Header: make(http.Header),
	}
	if password != "" {
		request.Header.Set("Proxy-Authorization", client.ManagedProxyAuthorization(password))
	}
	if err := request.Write(conn); err != nil {
		return err
	}
	reader := bufio.NewReader(conn)
	response, err := http.ReadResponse(reader, request)
	if err != nil {
		return err
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("CONNECT failed with HTTP status %d", response.StatusCode)
	}
	secure := tls.Client(&protocol.BufConn{Conn: conn, R: reader}, &tls.Config{
		ServerName: domain, MinVersion: tls.VersionTLS12,
	})
	return secure.HandshakeContext(ctx)
}

// GPT: Watch relay availability and the effective persistent firewall rules.
func (r *windowsRoute) watch(run *windowsRouteRun) {
	ticker := time.NewTicker(8 * time.Second)
	defer ticker.Stop()
	lost := false
	for {
		select {
		case <-run.ctx.Done():
			r.action.Lock()
			if r.run == run {
				r.setResult("blocked", "failed")
			}
			r.action.Unlock()
			return
		case <-ticker.C:
			var policy *invitePolicyView
			var code string
			guarded := r.verifyProtection(run.ctx, run)
			if guarded {
				policy, code = fetchWindowsPolicy(run.ctx, &run.invite)
			}
			if !r.action.TryLock() {
				continue
			}
			lost = r.checkOwner(run, lost, guarded, policy, code)
			r.action.Unlock()
		}
	}
}

// #GPT: Publish exhausted quotas with a blocked status and recheck when allowance returns.
func (r *windowsRoute) checkOwner(run *windowsRouteRun, lost, guarded bool, policy *invitePolicyView, code string) bool {
	if r.run != run || run.ctx.Err() != nil {
		return lost
	}
	if !guarded {
		r.setResult("unguarded", "failed")
		return true
	}
	view := r.status()
	if code != "" || policy.Owner != view.Owner || !slices.Contains(policy.Domains, run.domain) {
		r.setResult("blocked", "failed")
		return true
	}
	exhausted := quotaExhausted(policy)
	r.mu.Lock()
	r.view.Policy = policy
	if exhausted {
		r.view.State, r.view.Probe, r.view.CheckedAt = "blocked", "failed", time.Now().Format(time.RFC3339)
	}
	r.mu.Unlock()
	if exhausted {
		return true
	}
	if lost || quotaExhausted(view.Policy) {
		r.probe(run.ctx, run)
		return r.status().State != "ready"
	}
	if egress := policy.LastEgress; egress != nil && egress.Host == run.domain &&
		egress.CheckedAt.After(run.start) && (egress.Outcome == "blocked" || egress.Outcome == "failed") {
		r.setResult("blocked", "failed")
		return true
	}
	return false
}
