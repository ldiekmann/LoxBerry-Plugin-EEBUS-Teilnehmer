package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	shipapi "github.com/evcc-io/ship-go/api"
)

//go:embed admin.html
var adminHTML string

var adminTemplate = template.Must(template.New("admin").Funcs(template.FuncMap{
	"reason": displayReason,
	"watts": func(value *float64) string {
		if value == nil {
			return "—"
		}
		return strconv.FormatFloat(*value, 'f', -1, 64)
	},
	"stamp": func(t *time.Time) string {
		if t == nil {
			return "—"
		}
		return t.Local().Format("02.01.2006 15:04:05 MST")
	},
}).Parse(adminHTML))

type admin struct {
	b           *bridge
	path        string
	reload      chan struct{}
	csrf        string
	apply       sync.Mutex
	saved       bool
	configError bool
}

type page struct {
	JournalError                                  bool
	Version, CSRF, SKI, SHIP, MQTT, Pair, Message string
	C                                             config
	S                                             snapshot
	Interfaces                                    []netChoice
	Devices                                       []shipapi.RemoteMdnsService
	Lines                                         []string
	EMSStatus                                     string
	EMS                                           []emsRow
	MissingInterface                              bool
	ConfigError, PasswordSet                      bool
}

func newAdmin(b *bridge, path string, reload chan struct{}, configErr error) *admin {
	return &admin{b: b, path: path, reload: reload, csrf: rand.Text(), configError: configErr != nil}
}

func displayReason(reason string) string {
	switch reason {
	case "deaktiviert":
		return "EEBUS deaktiviert"
	case "keine_gegenstelle":
		return "Keine Gegenstelle ausgewählt"
	case "getrennt":
		return "SHIP getrennt"
	case "lebenszeichen_ausgeblieben":
		return "EEBUS-Heartbeat ausgeblieben"
	case "limit_abgelaufen":
		return "Limit abgelaufen"
	case "warte_auf_limit":
		return "Warte auf erstes Limit"
	case "ersatzwerte_fehlen":
		return "Beide Ersatzwerte müssen festgelegt werden"
	case "dienst_nicht_bereit":
		return "Warte auf SHIP-Start"
	case "spine_sync_ausstehend":
		return "Warte auf SPINE-Deaktivierung"
	case "spine_bestaetigung_fehlt":
		return "SPINE-Schreibbestätigung fehlt – Vorgabe ungültig"
	case "initialisierung":
		return "Initialisierung – Ersatzwert"
	case "failsafe":
		return "Failsafe – Ersatzwert"
	case "freigabe_kontrolliert":
		return "Keine aktive EEBUS-Vorgabe (kontrolliert)"
	case "freigabe_autonom":
		return "Keine aktive EEBUS-Vorgabe (autonom)"
	case "eebus":
		return "EEBUS"
	default:
		return reason
	}
}

func (a *admin) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; script-src 'self'; connect-src 'self'; style-src 'unsafe-inline'; form-action 'self'; base-uri 'none'; frame-ancestors 'self'")
	if r.URL.Query().Get("view") == "status" {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "Methode nicht erlaubt.", http.StatusMethodNotAllowed)
		} else if a.restarting() {
			http.Error(w, "Der Dienst startet neu.", http.StatusServiceUnavailable)
		} else {
			a.writeStatus(w)
		}
		return
	}
	var message string
	logMode := r.URL.Query().Get("protokoll")
	if logMode == "anzeigen" || logMode == "download" || logMode == "regel-csv" || logMode == "regel-csv-archiv" {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "Methode nicht erlaubt.", http.StatusMethodNotAllowed)
			return
		}
		if logMode == "regel-csv" || logMode == "regel-csv-archiv" {
			a.writeJournal(w, logMode == "regel-csv-archiv")
		} else {
			a.writeLog(w, logMode == "download")
		}
		return
	}
	switch r.Method {
	case http.MethodGet:
		if a.restarting() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if r.URL.Query().Get("neustart") == "1" {
			message = "Die Bedienoberfläche ist wieder erreichbar."
		}
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Formular konnte nicht gelesen werden.", http.StatusBadRequest)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("csrf")), []byte(a.csrf)) != 1 {
			http.Error(w, "Anfrage abgelehnt. Plugin-Seite neu laden.", http.StatusForbidden)
			return
		}
		if err := a.save(r); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			message = err.Error()
		} else {
			w.Header().Set("Location", "?neustart=1")
			w.WriteHeader(http.StatusSeeOther)
			return
		}
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Methode nicht erlaubt.", http.StatusMethodNotAllowed)
		return
	}
	p := a.statusPage()
	p.Interfaces = interfaces()
	p.Message = message
	p.MissingInterface = p.C.Interface != ""
	for _, iface := range p.Interfaces {
		if iface.Name == p.C.Interface {
			p.MissingInterface = false
		}
	}
	_ = adminTemplate.Execute(w, p)
}

func (a *admin) restarting() bool {
	a.apply.Lock()
	defer a.apply.Unlock()
	return a.saved
}

func (a *admin) statusPage() page {
	p := page{Version: version, CSRF: a.csrf, SKI: a.b.ski, C: a.b.cfg,
		ConfigError: a.configError, PasswordSet: a.b.cfg.Password != ""}
	p.C.Password = ""
	p.JournalError = a.b.journal == nil || a.b.journal.failed()
	a.b.mu.Lock()
	p.S = a.b.stateLocked(time.Now())
	p.SHIP, p.MQTT, p.Pair = a.b.shipStatus, a.b.mqttStatus, a.b.pairState
	p.Devices = append(p.Devices, a.b.discovered...)
	p.EMSStatus = a.b.emsStatus
	for i, field := range emsFields {
		p.EMS = append(p.EMS, emsRow{Label: field.label, Value: a.b.ems[i]})
	}
	p.Lines = slices.Clone(a.b.lines[max(0, len(a.b.lines)-30):])
	a.b.mu.Unlock()
	slices.Reverse(p.Lines)
	return p
}

func (a *admin) writeStatus(w http.ResponseWriter) {
	p := a.statusPage()
	fragments := make(map[string]string)
	var fragment bytes.Buffer
	for _, name := range []string{"status", "paired-peer", "unpair", "discovery", "ems", "journal-health", "log-lines", "config-health"} {
		fragment.Reset()
		if err := adminTemplate.ExecuteTemplate(&fragment, name, p); err != nil {
			http.Error(w, "Status konnte nicht erstellt werden.", http.StatusInternalServerError)
			return
		}
		fragments[name] = fragment.String()
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(struct {
		Sampled   string            `json:"sampled"`
		CSRF      string            `json:"csrf"`
		Fragments map[string]string `json:"fragments"`
	}{Sampled: p.S.Sampled.Format(time.RFC3339), CSRF: p.CSRF, Fragments: fragments})
}

func (a *admin) writeJournal(w http.ResponseWriter, archived bool) {
	if a.b.journal == nil {
		http.Error(w, "Regelprotokoll nicht verfügbar.", http.StatusServiceUnavailable)
		return
	}
	file, size, err := a.b.journal.open(archived)
	if archived && errors.Is(err, os.ErrNotExist) {
		http.Error(w, "Es ist noch kein Regelprotokoll archiviert.", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Regelprotokoll kann nicht gelesen werden.", http.StatusServiceUnavailable)
		return
	}
	defer file.Close()
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(2 * time.Minute))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	name := journalName
	if archived {
		name = journalArchiveName
	}
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	_, _ = io.Copy(w, io.NewSectionReader(file, 0, size))
}

func (a *admin) writeLog(w http.ResponseWriter, download bool) {
	a.b.mu.Lock()
	lines := slices.Clone(a.b.lines)
	a.b.mu.Unlock()

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if download {
		w.Header().Set("Content-Disposition", `attachment; filename="eebus-dienstprotokoll.log"`)
	}
	slices.Reverse(lines)
	if len(lines) == 0 {
		_, _ = io.WriteString(w, "Noch keine Meldungen.\n")
		return
	}
	_, _ = io.WriteString(w, strings.Join(lines, "\n")+"\n")
}

func (a *admin) save(r *http.Request) error {
	a.apply.Lock()
	defer a.apply.Unlock()
	if a.saved {
		return errors.New("Der Dienst übernimmt bereits eine Änderung. Bitte Seite aktualisieren.")
	}
	c := a.b.cfg
	value := r.PostForm.Get
	switch value("action") {
	case "save":
		c.Enabled = value("enabled") == "1"
		c.Interface = value("interface")
		c.Broker, c.Topic, c.User = strings.TrimSpace(value("broker")), strings.TrimSpace(value("topic")), value("user")
		if value("clear_password") == "1" {
			c.Password = ""
		} else if value("password") != "" {
			c.Password = value("password")
		}
		fields := []struct {
			name   string
			target *int
		}{
			{"ship_port", &c.ShipPort}, {"nominal_lpc", &c.NominalLPC}, {"nominal_lpp", &c.NominalLPP},
			{"failsafe_hours", &c.FailsafeHours}, {"fallback_lpc", &c.FallbackLPC}, {"fallback_lpp", &c.FallbackLPP},
		}
		for _, field := range fields {
			number, err := strconv.Atoi(value(field.name))
			if err != nil {
				return errors.New("Alle Leistungs-, Port- und Zeitfelder benötigen ganze Zahlen.")
			}
			*field.target = number
		}
		if c.Interface != "" && c.Interface != a.b.cfg.Interface {
			found := false
			for _, iface := range interfaces() {
				found = found || iface.Name == c.Interface
			}
			if !found {
				return errors.New("Die gewählte Netzwerkschnittstelle ist nicht vorhanden.")
			}
		}
	case "pair":
		c.PeerSKI = normalizeSKI(value("peer"))
		if c.PeerSKI == "" || c.PeerSKI == a.b.ski {
			return errors.New("SKI der Gegenstelle eingeben. Die eigene SKI ist hierfür ungültig.")
		}
	case "unpair":
		c.PeerSKI = ""
	default:
		return errors.New("Unbekannte Aktion.")
	}
	if err := c.validate(); err != nil {
		return err
	}
	if err := saveConfig(a.path, c); err != nil {
		a.b.report("Speichern fehlgeschlagen: %v", err)
		return errors.New("Konfiguration konnte nicht gespeichert werden. Dateirechte und Installationsprotokoll prüfen.")
	}
	a.saved = true
	close(a.reload)
	return nil
}
