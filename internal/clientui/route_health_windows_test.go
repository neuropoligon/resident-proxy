package clientui

import (
	"context"
	"testing"

	"exitnode/internal/protocol"
)

func TestWindowsRouteQuota(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		day, used, month, monthlyUsed int64
		blocked                       bool
	}{
		{"daily", 100, 100, 500, 110, true},
		{"monthly", 100, 20, 500, 501, true},
		{"within limits", 100, 99, 500, 499, false},
		{"unlimited", 0, 100, 0, 500, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := &windowsRouteRun{ctx: context.Background(), domain: "example.org"}
			r := &windowsRoute{run: run, view: systemRouteView{State: "ready", Probe: "ok", Owner: "test", Enabled: true}}
			p := &invitePolicyView{Policy: protocol.Policy{Owner: "test", Domains: []string{run.domain},
				DayBytes: tc.day, DayUsed: tc.used, MonthBytes: tc.month, MonthUsed: tc.monthlyUsed}}
			lost := r.checkOwner(run, false, true, p, "")
			v := r.status()
			if lost != tc.blocked || v.Policy != p || !v.Enabled {
				t.Fatalf("unexpected result: lost=%v view=%+v", lost, v)
			}
			if !tc.blocked {
				if v.State != "ready" || v.Probe != "ok" {
					t.Fatal("available route blocked")
				}
				return
			}
			if v.State != "blocked" || v.Probe != "failed" {
				t.Fatal("exhausted route remained ready")
			}
			r.setResult("changing", "")
			r.probe(run.ctx, run)
			if r.status().State != "blocked" {
				t.Fatal("startup probe ignored quota")
			}
		})
	}
}
