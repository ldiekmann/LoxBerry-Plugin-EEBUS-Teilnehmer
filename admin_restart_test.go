package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServiceWaitStopsAfterBoundedRetries(t *testing.T) {
	w := httptest.NewRecorder()
	writeServiceWait(w, httptest.NewRequest(http.MethodGet, "/panel.cgi?neustart=1&versuch=9", nil))
	if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "url=?neustart=1&amp;versuch=10") {
		t.Fatalf("waiting page did not schedule retry: %s", w.Body.String())
	}
	w = httptest.NewRecorder()
	writeServiceWait(w, httptest.NewRequest(http.MethodGet, "/panel.cgi?neustart=1&versuch=10", nil))
	if strings.Contains(w.Body.String(), "http-equiv") || !strings.Contains(w.Body.String(), "Jetzt erneut versuchen") {
		t.Fatal("retry limit did not present a manual fallback")
	}
}

func TestCGIRestartFlow(t *testing.T) {
	if os.Getenv("EEBUS_TEST_NETWORK") != "1" {
		t.Skip("set EEBUS_TEST_NETWORK=1 to run the local CGI socket test")
	}
	t.Setenv("REMOTE_USER", "admin")
	dir, err := os.MkdirTemp("/tmp", "eebus-cgi-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket := filepath.Join(dir, "a.sock")
	cfgPath := filepath.Join(dir, "bridge.json")
	cfg := defaults()
	reload := make(chan struct{})
	start := func(c config) (*http.Server, *admin) {
		t.Helper()
		listener, err := net.Listen("unix", socket)
		if err != nil {
			t.Fatal(err)
		}
		handler := newAdmin(&bridge{cfg: c, ski: strings.Repeat("a", 40)}, cfgPath, reload, nil)
		server := &http.Server{Handler: handler}
		t.Cleanup(func() { _ = server.Close() })
		go func() { _ = server.Serve(listener) }()
		return server, handler
	}
	server, admin := start(cfg)
	proxy := cgiHandler(socket)
	ski := strings.Repeat("b", 40)
	data := url.Values{"csrf": {admin.csrf}, "action": {"pair"}, "peer": {ski}}
	post := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/panel.cgi", strings.NewReader(data.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		proxy.ServeHTTP(w, r)
		return w
	}
	get := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		proxy.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/panel.cgi?neustart=1", nil))
		return w
	}
	status := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		proxy.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/panel.cgi?view=status", nil))
		return w
	}
	t.Setenv("REMOTE_USER", "")
	if got := status(); got.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status returned %d", got.Code)
	}
	t.Setenv("REMOTE_USER", "admin")

	got := post()
	if got.Code != http.StatusSeeOther || got.Header().Get("Location") != "?neustart=1" {
		t.Fatalf("expected a redirect to a GET: status %d, headers %v", got.Code, got.Header())
	}
	if got = get(); got.Code != http.StatusServiceUnavailable || !strings.Contains(got.Body.String(), "Einstellungen gespeichert") {
		t.Fatalf("restarting old service presented stale page: %d", got.Code)
	}
	if got = status(); got.Code != http.StatusServiceUnavailable || strings.Contains(got.Body.String(), "http-equiv") {
		t.Fatalf("restarting service returned an unexpected status response: %d %s", got.Code, got.Body)
	}
	_ = server.Close()
	if got = status(); got.Code != http.StatusServiceUnavailable || strings.Contains(got.Body.String(), "http-equiv") {
		t.Fatalf("offline status returned an unexpected response: %d %s", got.Code, got.Body)
	}
	if got = get(); got.Code != http.StatusServiceUnavailable || !strings.Contains(got.Body.String(), "versuch=1") {
		t.Fatalf("offline service did not trigger a retry: %d", got.Code)
	}
	if got = post(); got.Code != http.StatusServiceUnavailable || strings.Contains(got.Body.String(), "http-equiv") {
		t.Fatalf("failed POST scheduled a retry: %d", got.Code)
	}

	saved, err := loadConfig(cfgPath)
	if err != nil || saved.PeerSKI != ski {
		t.Fatalf("unexpected saved peer: %q, %v", saved.PeerSKI, err)
	}
	_, restarted := start(saved)
	if got = get(); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), ski) ||
		strings.Contains(got.Body.String(), "http-equiv") {
		t.Fatal("new service did not render status with the saved peer")
	}
	if got = status(); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), restarted.csrf) ||
		!strings.Contains(got.Body.String(), ski) {
		t.Fatalf("new service did not return status with the saved peer and fresh token: %d %s", got.Code, got.Body)
	}
}
