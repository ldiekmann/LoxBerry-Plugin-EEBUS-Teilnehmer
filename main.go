package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/cgi"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

const socketPath = "/run/loxberry-eebus-bridge/admin.sock"

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)
	if len(os.Args) < 2 {
		log.Fatal("Aufruf: eebus-bridge {run|cgi|version}")
	}
	switch os.Args[1] {
	case "version":
		fmt.Println(version)
	case "cgi":
		path := socketPath
		if len(os.Args) == 3 {
			path = os.Args[2]
		}
		if err := cgi.Serve(cgiHandler(path)); err != nil {
			log.Fatal(err)
		}
	case "run":
		fs := flag.NewFlagSet("run", flag.ExitOnError)
		dir := fs.String("config-dir", "", "Pfad der Plugin-Konfiguration")
		socket := fs.String("socket", socketPath, "Unix-Socket für die Administration")
		_ = fs.Parse(os.Args[2:])
		if *dir == "" {
			log.Fatal("config-dir fehlt")
		}
		if err := run(*dir, *socket); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatal("Unbekannter Aufruf")
	}
}

func run(dir, socket string) error {
	syscall.Umask(0077)
	cfgPath := filepath.Join(dir, "bridge.json")
	cfg, cfgErr := loadConfig(cfgPath)
	if cfgErr != nil {
		cfg = defaults()
	}
	certificate, ski, err := loadIdentity(filepath.Join(dir, "identity.pem"))
	if err != nil {
		return fmt.Errorf("EEBUS-Zertifikat: %w", err)
	}
	listener, err := net.Listen("unix", socket)
	if err != nil {
		return fmt.Errorf("Admin-Socket: %w", err)
	}
	defer listener.Close()
	b := &bridge{journal: &journal{path: filepath.Join(dir, journalName)}, cfg: cfg, ski: ski, shipStatus: "Deaktiviert", mqttStatus: "Wird gestartet"}
	if cfgErr != nil {
		b.report("Konfigurationsdatei konnte nicht verwendet werden: %v", cfgErr)
	}
	b.journal.append(journalRecord{at: time.Now(), event: "dienststart", peer: cfg.PeerSKI})
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	reload := make(chan struct{})
	server := &http.Server{Handler: newAdmin(b, cfgPath, reload, cfgErr),
		ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 5 * time.Second,
		MaxHeaderBytes: 8192}
	serverErr := make(chan error, 1)
	go func() { serverErr <- server.Serve(listener) }()
	mqttDone, shipDone, journalDone := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() { defer close(journalDone); b.runJournal(ctx) }()
	go func() { defer close(mqttDone); b.runMQTT(ctx) }()
	go func() { defer close(shipDone); b.runSHIP(ctx, certificate) }()
	b.report("EEBUS-Teilnehmer %s gestartet", version)

	var result error
	select {
	case <-ctx.Done():
	case <-reload:
		b.report("Konfiguration gespeichert. Der Dienst lädt sie beim Neustart.")
	case result = <-serverErr:
	}
	cancel()
	shutdown, stop := context.WithTimeout(context.Background(), 7*time.Second)
	defer stop()
	_ = server.Shutdown(shutdown)
	select {
	case <-mqttDone:
	case <-shutdown.Done():
	}
	select {
	case <-shipDone:
	case <-shutdown.Done():
	}
	select {
	case <-journalDone:
		b.journal.append(journalRecord{at: time.Now(), event: "dienstende", peer: cfg.PeerSKI})
	case <-shutdown.Done():
	}
	return result
}

func (b *bridge) runSHIP(ctx context.Context, certificate tls.Certificate) {
	if !b.cfg.Enabled {
		return
	}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	previous := ""
	prepared := false
	for {
		if ctx.Err() != nil {
			return
		}
		err := checkInterface(b.cfg.Interface)
		if err == nil && !prepared {
			err = b.prepareSHIP(certificate)
			prepared = err == nil
		}
		if err == nil {
			err = b.ship.Start()
		}
		if err == nil {
			break
		}
		b.mu.Lock()
		b.shipStatus = err.Error()
		b.mu.Unlock()
		if previous != err.Error() {
			b.report("EEBUS-Start wird wiederholt: %v", err)
			previous = err.Error()
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
	b.startControl(time.Now())
	b.mu.Lock()
	b.shipStatus = "Aktiv"
	b.mu.Unlock()
	b.report("SHIP gestartet, mDNS auf %s, TCP-Port %d", b.cfg.Interface, b.cfg.ShipPort)
	// Advance both state machines and synchronize SPINE even without MQTT
	// clients or an open administration page.
	controlTick := time.NewTicker(time.Second)
	defer controlTick.Stop()
	for {
		select {
		case <-ctx.Done():
			b.ship.Shutdown()
			return
		case <-controlTick.C:
			b.reconcileSPINE(false)
			b.reconcileSPINE(true)
		}
	}
}

func cgiHandler(path string) http.Handler {
	client := &http.Client{Timeout: 6 * time.Second, Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", path)
		},
	}, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	exportClient := *client
	exportClient.Timeout = 2 * time.Minute
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if os.Getenv("REMOTE_USER") == "" {
			w.Header().Set("WWW-Authenticate", `Basic realm="Loxberry Administration"`)
			http.Error(w, "LoxBerry-Administrator-Anmeldung erforderlich.", http.StatusUnauthorized)
			return
		}
		target := &url.URL{Scheme: "http", Host: "plugin", Path: "/", RawQuery: r.URL.RawQuery}
		req, err := http.NewRequestWithContext(r.Context(), r.Method, target.String(), r.Body)
		if err != nil {
			http.Error(w, "Ungültige Anfrage.", http.StatusBadRequest)
			return
		}
		req.Header.Set("Content-Type", r.Header.Get("Content-Type"))
		req.ContentLength = r.ContentLength
		requestClient := client
		logMode := r.URL.Query().Get("protokoll")
		statusRequest := r.URL.Query().Get("view") == "status"
		if r.Method == http.MethodGet && (logMode == "regel-csv" || logMode == "regel-csv-archiv") {
			requestClient = &exportClient
		}
		resp, err := requestClient.Do(req)
		if err != nil {
			if statusRequest {
				http.Error(w, "Status derzeit nicht verfügbar.", http.StatusServiceUnavailable)
				return
			}
			if r.Method == http.MethodGet {
				switch logMode {
				case "anzeigen", "download", "regel-csv", "regel-csv-archiv":
					http.Error(w, "Dienstprotokoll derzeit nicht verfügbar.", http.StatusServiceUnavailable)
				default:
					writeServiceWait(w, r)
				}
				return
			}
			message := "Speicherung konnte nicht bestätigt werden. Plugin erneut öffnen und Einstellungen prüfen."
			if errors.Is(err, context.DeadlineExceeded) {
				message = "Zeitlimit für die Speicherbestätigung erreicht. Plugin erneut öffnen und Einstellungen prüfen."
			}
			http.Error(w, message, http.StatusServiceUnavailable)
			return
		}
		defer resp.Body.Close()
		if r.Method == http.MethodGet && !statusRequest && logMode == "" && resp.StatusCode == http.StatusServiceUnavailable {
			writeServiceWait(w, r)
			return
		}
		for _, name := range []string{"Content-Type", "Content-Length", "Content-Disposition", "Content-Security-Policy", "X-Content-Type-Options", "X-Frame-Options", "Allow", "Location"} {
			if value := resp.Header.Get(name); value != "" {
				w.Header().Set(name, value)
			}
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	})
}

func writeServiceWait(w http.ResponseWriter, r *http.Request) {
	const maxAttempts = 10
	query := r.URL.Query()
	attempt, _ := strconv.Atoi(query.Get("versuch"))
	attempt = max(0, attempt)
	restarting := query.Get("neustart") == "1"

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'self'")
	w.WriteHeader(http.StatusServiceUnavailable)
	_, _ = io.WriteString(w, `<!doctype html><html lang="de"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>EEBUS-Teilnehmer · Dienststatus</title>
<style>body{margin:0;padding:1.5rem;font:16px/1.5 system-ui,sans-serif;background:#f3f4f2;color:#232a25}main{max-width:45rem;margin:auto;border:1px solid #a4ada1;border-radius:.5rem;padding:1rem;background:#fff}h1{font-size:1.25rem;margin:0}a{color:#355d18}</style>`)
	if attempt < maxAttempts {
		next := url.Values{"versuch": {strconv.Itoa(attempt + 1)}}
		if restarting {
			next.Set("neustart", "1")
		}
		// The relative URL keeps the request in the authenticated plugin directory.
		fmt.Fprintf(w, `<meta http-equiv="refresh" content="2;url=?%s">`, template.HTMLEscapeString(next.Encode()))
		_, _ = io.WriteString(w, "</head><body><main>")
		if restarting {
			_, _ = io.WriteString(w, "<h1>Einstellungen gespeichert</h1><p>Der Dienst startet neu. Diese Seite aktualisiert sich automatisch.</p>")
		} else {
			_, _ = io.WriteString(w, "<h1>Warte auf den EEBUS-Dienst</h1><p>Diese Seite aktualisiert sich automatisch, sobald der Dienst wieder erreichbar ist.</p>")
		}
	} else {
		_, _ = io.WriteString(w, "</head><body><main><h1>EEBUS-Dienst weiterhin nicht erreichbar</h1><p>Prüfe den Dienststatus oder das Installationsprotokoll in LoxBerry.</p>")
	}
	_, _ = io.WriteString(w, `<a href="?">Jetzt erneut versuchen</a></main></body></html>`)
}
