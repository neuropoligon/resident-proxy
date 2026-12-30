package clientui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type testRouteBackend struct {
	actions []string
}

func (*testRouteBackend) close() {}

func (*testRouteBackend) status() systemRouteView {
	return systemRouteView{Preview: true, State: "off"}
}

func (b *testRouteBackend) execute(_ context.Context, req routeAction) string {
	b.actions = append(b.actions, req.Action)
	return ""
}

func TestPreviewRouteRequiresTokenAndSameOrigin(t *testing.T) {
	const origin, token = "http://127.0.0.1:17893", "preview-test-token"
	backend := &testRouteBackend{}
	route := &systemRoute{origin: origin, token: token, backend: backend}
	for _, tc := range []struct {
		method, token, origin string
		want                  int
	}{
		{http.MethodGet, "", "", http.StatusForbidden},
		{http.MethodGet, token, "", http.StatusOK},
		{http.MethodPost, token, "https://outside.example", http.StatusForbidden},
		{http.MethodPost, "", origin, http.StatusForbidden},
		{http.MethodPost, token, origin, http.StatusOK},
	} {
		req := httptest.NewRequest(tc.method, origin+"/api/system-route", strings.NewReader(`{"action":"start"}`))
		req.Header.Set(routeHeader, tc.token)
		req.Header.Set("X-Requested-With", "exitnode")
		req.Header.Set("Origin", tc.origin)
		res := httptest.NewRecorder()
		route.serve(res, req)
		if res.Code != tc.want {
			t.Errorf("%s with Origin %q returned %d, want %d", tc.method, tc.origin, res.Code, tc.want)
		}
	}
	if len(backend.actions) != 1 || backend.actions[0] != "start" {
		t.Fatalf("authorized actions = %v", backend.actions)
	}
}
