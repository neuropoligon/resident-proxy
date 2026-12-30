package ui

import (
	_ "embed"
	"encoding/json"
	"net/http"

	"exitnode/internal/egress"
)

// GPT: Apply only a valid explicit owner mode using the existing local POST protection.
func (h *handler) setEgressMode(w http.ResponseWriter, r *http.Request) {
	if !checkPost(w, r) {
		return
	}
	var body struct {
		Mode string            `json:"mode"`
		VPN  *egress.VPNConfig `json:"vpn"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	var err error
	if body.VPN != nil {
		err = h.ctrl.SetEgressSettings(r.Context(), body.Mode, *body.VPN)
	} else {
		err = h.ctrl.SetEgressMode(body.Mode)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(`{"ok":true}`))
}

// GPT: Enumerate available Linux VPN links through the same loopback-only panel.
func (h *handler) getVPNInterfaces(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	names, err := egress.VPNInterfaces(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(names)
}

type EgressCheckResult struct {
	Host         string `json:"host"`
	Mode         string `json:"mode"`
	DNSStatus    string `json:"dns_status,omitempty"`
	DNSInterface string `json:"dns_interface,omitempty"`
	Status       string `json:"status"`
	Kind         string `json:"kind,omitempty"`
	Interface    string `json:"interface,omitempty"`
}

type VPNChoice struct {
	egress.VPNConfig
	Label string `json:"label,omitempty"`
}

type VPNFinderResult struct {
	Status  string      `json:"status"`
	Choices []VPNChoice `json:"choices,omitempty"`
}

// GPT: Both outbound checks require an explicit request from the local owner panel.
func readEgressCheckHost(w http.ResponseWriter, r *http.Request) (string, bool) {
	if !checkPost(w, r) {
		return "", false
	}
	if r.Header.Get("Origin") != "http://"+r.Host {
		http.Error(w, "forbidden", http.StatusForbidden)
		return "", false
	}
	var body struct {
		Host string `json:"host"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return "", false
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	return body.Host, true
}

func (h *handler) checkEgress(w http.ResponseWriter, r *http.Request) {
	if host, ok := readEgressCheckHost(w, r); ok {
		_ = json.NewEncoder(w).Encode(h.ctrl.CheckEgress(r.Context(), host))
	}
}

func (h *handler) findVPN(w http.ResponseWriter, r *http.Request) {
	if host, ok := readEgressCheckHost(w, r); ok {
		_ = json.NewEncoder(w).Encode(h.ctrl.FindVPN(r.Context(), host))
	}
}

//go:embed egress.js
var egressJS []byte

//go:embed vpn_finder.js
var vpnFinderJS []byte

func serveVPNFinderJS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(vpnFinderJS)
}

func serveEgressJS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(egressJS)
}
