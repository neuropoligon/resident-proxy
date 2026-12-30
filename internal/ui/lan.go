package ui

import (
	_ "embed"
	"encoding/json"
	"net/http"
)

//go:embed lan.js
var lanJS []byte

func serveLANJS(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(lanJS)
}

// GPT: Change a LAN listener only through the protected local panel.
func (h *handler) setLAN(w http.ResponseWriter, r *http.Request) {
	if !checkPost(w, r) {
		return
	}
	ctrl, ok := h.ctrl.(interface{ SetLAN(string) error })
	if !ok {
		http.Error(w, "lan_config_disabled", http.StatusBadRequest)
		return
	}
	var body struct {
		Address string `json:"address"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if err := ctrl.SetLAN(body.Address); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte("{\"ok\":true}"))
}
