package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"exitnode/internal/egress"
)

type egressControllerFixture struct {
	Controller
	mode string
	vpn  egress.VPNConfig
	host string
}

func (c *egressControllerFixture) SetEgressMode(mode string) error {
	c.mode = mode
	return nil
}

func (c *egressControllerFixture) SetEgressSettings(_ context.Context, mode string, vpn egress.VPNConfig) error {
	c.mode, c.vpn = mode, vpn
	return nil
}

func (c *egressControllerFixture) CheckEgress(_ context.Context, host string) EgressCheckResult {
	c.host = host
	return EgressCheckResult{Host: host, Mode: c.mode, Status: "connected"}
}

func (c *egressControllerFixture) FindVPN(_ context.Context, host string) VPNFinderResult {
	c.host = host
	return VPNFinderResult{Status: "found", Choices: []VPNChoice{{VPNConfig: egress.VPNConfig{Interface: "vpn0", DNS: "10.77.0.1"}}}}
}

func TestVPNFinderRequiresLocalOriginAndHeader(t *testing.T) {
	ctrl := &egressControllerFixture{}
	h := &handler{ctrl: ctrl}
	for _, origin := range []string{"https://elsewhere.example", "http://localhost:17891"} {
		req := httptest.NewRequest(http.MethodPost, "http://localhost:17891/api/egress/vpn/find", strings.NewReader(`{"host":"example.com"}`))
		req.Header.Set("Origin", origin)
		req.Header.Set("X-Requested-With", "exitnode")
		resp := httptest.NewRecorder()
		h.findVPN(resp, req)
		if origin != "http://localhost:17891" {
			if resp.Code != http.StatusForbidden || ctrl.host != "" {
				t.Fatal("cross-origin request started discovery")
			}
			continue
		}
		if resp.Code != http.StatusOK || ctrl.host != "example.com" || !strings.Contains(resp.Body.String(), `"interface":"vpn0"`) {
			t.Fatalf("unexpected discovery response: %d %s", resp.Code, resp.Body)
		}
	}
}

func TestEgressCheckRequiresLocalOriginAndHeader(t *testing.T) {
	ctrl := &egressControllerFixture{mode: "vpn"}
	h := &handler{ctrl: ctrl}
	for _, tc := range []struct {
		origin string
		header string
		code   int
	}{
		{"http://localhost:17891", "", http.StatusForbidden},
		{"", "exitnode", http.StatusForbidden},
		{"https://elsewhere.example", "exitnode", http.StatusForbidden},
		{"http://localhost:17891", "exitnode", http.StatusOK},
	} {
		req := httptest.NewRequest(http.MethodPost, "http://localhost:17891/api/egress/check", strings.NewReader(`{"host":"example.com"}`))
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("X-Requested-With", tc.header)
		resp := httptest.NewRecorder()
		h.checkEgress(resp, req)
		if resp.Code != tc.code || (ctrl.host == "example.com") != (tc.code == http.StatusOK) {
			t.Fatalf("origin %q, header %q: status=%d probe=%q", tc.origin, tc.header, resp.Code, ctrl.host)
		}
	}
}

func TestEgressChangeRequiresProtectedPost(t *testing.T) {
	ctrl := &egressControllerFixture{mode: "system"}
	h := &handler{ctrl: ctrl}
	req := httptest.NewRequest(http.MethodPost, "/api/egress", strings.NewReader(`{"mode":"direct"}`))
	resp := httptest.NewRecorder()
	h.setEgressMode(resp, req)
	if resp.Code != http.StatusForbidden || ctrl.mode != "system" {
		t.Fatal("unprotected request changed the egress policy")
	}
	req = httptest.NewRequest(http.MethodPost, "/api/egress", strings.NewReader(`{"mode":"direct"}`))
	req.Header.Set("X-Requested-With", "exitnode")
	resp = httptest.NewRecorder()
	h.setEgressMode(resp, req)
	if resp.Code != http.StatusOK || ctrl.mode != "direct" {
		t.Fatalf("protected request failed: %d %s", resp.Code, resp.Body)
	}
}

func TestVPNSettingsRequireProtectedPost(t *testing.T) {
	ctrl := &egressControllerFixture{mode: "vpn"}
	h := &handler{ctrl: ctrl}
	payload := `{"mode":"vpn","vpn":{"interface":"vpn0","dns":"10.77.0.1"}}`
	for _, protected := range []bool{false, true} {
		req := httptest.NewRequest(http.MethodPost, "/api/egress", strings.NewReader(payload))
		if protected {
			req.Header.Set("X-Requested-With", "exitnode")
		}
		resp := httptest.NewRecorder()
		h.setEgressMode(resp, req)
		if !protected && (resp.Code != http.StatusForbidden || ctrl.vpn.Interface != "") {
			t.Fatal("unprotected request changed the VPN settings")
		}
		if protected && (resp.Code != http.StatusOK || ctrl.vpn.Interface != "vpn0" || ctrl.vpn.DNS != "10.77.0.1") {
			t.Fatalf("protected request failed: %d %s", resp.Code, resp.Body)
		}
	}
}
