package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	shipapi "github.com/evcc-io/ship-go/api"
)

func TestAdminStatusReturnsLiveFragments(t *testing.T) {
	cfg := defaults()
	cfg.Enabled = true
	cfg.PeerSKI = strings.Repeat("b", 40)
	cfg.Broker = "ssl://broker.example:8883"
	cfg.Password = "never-render-this"
	cfg.FallbackLPC, cfg.FallbackLPP = 4200, 0
	now := time.Now()
	b := &bridge{cfg: cfg, ski: strings.Repeat("a", 40), connected: true,
		shipStatus: "Aktiv", mqttStatus: "Verbunden", emsStatus: "Abonniert",
		discovered: []shipapi.RemoteMdnsService{{Name: "Werkzeug <Test>"}},
		lines:      []string{"Neuer Protokolleintrag"}}
	b.startControl(now)
	b.heartbeat(cfg.PeerSKI, now, false)
	b.heartbeat(cfg.PeerSKI, now, true)
	b.setLimit(cfg.PeerSKI, now, false, ucapi.LoadLimit{Value: 4200, IsActive: true, Duration: time.Minute})
	b.setLimit(cfg.PeerSKI, now, true, ucapi.LoadLimit{Value: 0, IsActive: true, Duration: time.Minute})
	b.ems[0] = emsValue{Watts: 1500, Received: now}
	handler := newAdmin(b, "", make(chan struct{}), nil)

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/?view=status", nil))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/json; charset=utf-8" ||
		w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected status response: %d %v", w.Code, w.Header())
	}
	var response struct {
		Sampled   time.Time
		CSRF      string
		Fragments map[string]string
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Sampled.Before(now.Truncate(time.Second)) || response.CSRF != handler.csrf || len(response.Fragments) != 8 {
		t.Fatalf("incomplete status metadata: %s", w.Body)
	}
	for _, check := range []struct{ fragment, value string }{
		{"status", "LIMITED"}, {"status", "4200 W"}, {"status", "0 W"}, {"status", "EEBUS-Kommunikation"},
		{"ems", "1500 W"}, {"ems", "Abonniert"}, {"paired-peer", cfg.PeerSKI},
		{"unpair", `value="unpair"`}, {"discovery", "Werkzeug &lt;Test&gt;"},
		{"log-lines", "Neuer Protokolleintrag"}, {"journal-health", "Regelprotokoll"},
	} {
		if !strings.Contains(response.Fragments[check.fragment], check.value) {
			t.Errorf("fragment %q missing %q", check.fragment, check.value)
		}
	}
	if body := w.Body.String(); strings.Contains(body, cfg.Password) ||
		strings.Contains(body, cfg.Broker) || strings.Contains(body, "settings-form") {
		t.Fatal("status response exposed settings")
	}

	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/?view=status", nil))
	if w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != "GET" {
		t.Fatalf("status endpoint accepted a write: %d", w.Code)
	}
}

func TestAdminPairRequiresTokenAndPersistsPeer(t *testing.T) {
	cfg := defaults()
	cfg.Password = "never-render-this"
	b := &bridge{cfg: cfg, ski: "0011223344556677889900112233445566778899"}
	path := filepath.Join(t.TempDir(), "bridge.json")
	reload := make(chan struct{})
	handler := newAdmin(b, path, reload, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != 200 || strings.Contains(rec.Body.String(), cfg.Password) ||
		!strings.Contains(rec.Body.String(), handler.csrf) || !strings.Contains(rec.Body.String(), b.ski) {
		t.Fatal("administration page did not render correctly")
	}
	input := url.Values{"action": {"pair"}, "peer": {"FF:ee:dd:cc:bb:aa:99:88:77:66:55:44:33:22:11:00:aa:bb:cc:dd"}}
	post := func() int {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(input.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		handler.ServeHTTP(rec, req)
		return rec.Code
	}
	if post() != http.StatusForbidden {
		t.Fatal("configuration write without CSRF token")
	}
	input.Set("csrf", handler.csrf)
	if post() != http.StatusSeeOther {
		t.Fatal("valid pairing form did not redirect to GET")
	}
	got, err := loadConfig(path)
	if err != nil || got.PeerSKI != "ffeeddccbbaa99887766554433221100aabbccdd" || got.Password != cfg.Password {
		t.Fatal("correct SKI and credentials were not persisted")
	}
	select {
	case <-reload:
	default:
		t.Fatal("configuration was not scheduled for reload")
	}
}

func TestAdminShowsActiveZero(t *testing.T) {
	cfg := defaults()
	cfg.Enabled = true
	cfg.PeerSKI = strings.Repeat("a", 40)
	cfg.FallbackLPC, cfg.FallbackLPP = 4200, 0
	now := time.Now()
	b := &bridge{cfg: cfg, connected: true}
	b.startControl(now)
	b.heartbeat(cfg.PeerSKI, now, false)
	b.heartbeat(cfg.PeerSKI, now, true)
	b.setLimit(cfg.PeerSKI, now, true, ucapi.LoadLimit{Value: 0, IsActive: true})
	rec := httptest.NewRecorder()
	newAdmin(b, "", make(chan struct{}), nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(rec.Body.String(), "0 W</dd>") || !strings.Contains(rec.Body.String(), "</html>") {
		t.Fatal("HTML did not render active zero load and footer")
	}
}

func TestAdminShowsNewestLogFirst(t *testing.T) {
	const oldest = "older log record"
	const newest = "newer log record"
	b := &bridge{cfg: defaults(), lines: []string{oldest, newest}}
	handler := newAdmin(b, "", make(chan struct{}), nil)
	for range 2 {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		html := rec.Body.String()
		if !strings.Contains(html, newest+"\n"+oldest+"\n") {
			t.Fatal("administration page did not render newest log entry first")
		}
	}
	if b.lines[0] != oldest || b.lines[1] != newest {
		t.Fatal("rendering changed the log storage order")
	}
}
