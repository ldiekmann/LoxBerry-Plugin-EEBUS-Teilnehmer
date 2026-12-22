package main

import (
	"math"
	"time"

	ucapi "github.com/evcc-io/eebus-go/usecases/api"
)

type receivedLimit struct {
	Data     ucapi.LoadLimit
	Received time.Time
	Until    time.Time
}

// One independent protocol state per control direction, guarded by bridge.mu.
type directionControl struct {
	machine          *limitStateMachine
	wireAttached     bool
	limit            receivedLimit
	sessionHeartbeat bool
	awaitingUpdate   bool
	approvalAt       time.Time
	pendingLimit     ucapi.LoadLimit
	confirmationLost bool
	deactivate       bool
}

type limitView struct {
	OperatingState   operatingState `json:"betriebszustand"`
	StateSince       *time.Time     `json:"zustand_seit,omitempty"`
	LastHeartbeat    *time.Time     `json:"heartbeat_am,omitempty"`
	CommunicationOK  bool           `json:"kommunikation_ok"`
	SPINESyncPending bool           `json:"spine_sync_ausstehend"`
	Valid            bool           `json:"gueltig"`
	Active           bool           `json:"aktiv"`
	Fallback         bool           `json:"ersatzwert_aktiv"`
	LimitW           *float64       `json:"grenze_w"`
	SPINEWatts       *float64       `json:"spine_rohwert_w"`
	Received         *time.Time     `json:"empfangen_am,omitempty"`
	Expires          *time.Time     `json:"gueltig_bis,omitempty"`
	Reason           string         `json:"grund"`
}

type snapshot struct {
	Available       bool      `json:"mqtt_verfuegbar"`
	Connected       bool      `json:"ship_verbunden"`
	CommunicationOK bool      `json:"eebus_kommunikation_ok"`
	PeerSKI         string    `json:"gegenstelle_ski"`
	Sampled         time.Time `json:"zeitstempel"`
	LPC             limitView `json:"bezug"`
	LPP             limitView `json:"einspeisung"`
}

func limitAcceptable(value ucapi.LoadLimit, production bool) bool {
	return !math.IsNaN(value.Value) && !math.IsInf(value.Value, 0) &&
		math.Abs(value.Value) <= maxWatts && value.Duration >= 0 &&
		((production && value.Value <= 0) || (!production && value.Value >= 0))
}

// This is an internal callback deadline, not an EEBUS protocol timer.
const approvalCallbackTimeout = 5 * time.Second

func (d *directionControl) tick(now time.Time) {
	if d.awaitingUpdate && !now.Before(d.approvalAt.Add(approvalCallbackTimeout)) {
		d.awaitingUpdate = false
		d.confirmationLost = true
		d.deactivate = true
	}
	if d.machine == nil {
		return
	}
	previous := d.machine.state
	d.machine.tick(now)
	if previous == stateLimited && d.machine.state != stateLimited {
		d.deactivate = true
	}
}

// A transport disconnect invalidates the session, not the last heartbeat's
// protocol deadline. A new session requires a fresh heartbeat for writes.
func (d *directionControl) endSession() {
	d.sessionHeartbeat = false
	if d.awaitingUpdate {
		d.confirmationLost = true
		d.deactivate = true
	}
	d.awaitingUpdate = false
	if d.machine != nil {
		d.machine.recoveryHeartbeat = time.Time{}
	}
}

func (d *directionControl) view(c config, now time.Time, connected bool, fallback int) limitView {
	v := limitView{OperatingState: stateNotReady}
	switch {
	case !c.Enabled:
		v.Reason = "deaktiviert"
	case !c.fallbackConfigured():
		v.Reason = "ersatzwerte_fehlen"
	case c.PeerSKI == "":
		v.Reason = "keine_gegenstelle"
	case d.machine == nil:
		v.Reason = "dienst_nicht_bereit"
	default:
		m := d.machine
		v.OperatingState = m.state
		since := m.stateSince
		v.StateSince = &since
		if !m.lastHeartbeat.IsZero() {
			hb := m.lastHeartbeat
			v.LastHeartbeat = &hb
		}
		v.CommunicationOK = connected && d.sessionHeartbeat && m.heartbeatValid(now)
		v.SPINESyncPending = d.wireAttached && (d.deactivate || d.awaitingUpdate)
		if !d.limit.Received.IsZero() {
			received, raw := d.limit.Received, d.limit.Data.Value
			v.Received, v.SPINEWatts = &received, &raw
			if !d.limit.Until.IsZero() {
				until := d.limit.Until
				v.Expires = &until
			}
		}
		if d.confirmationLost {
			v.Reason = "spine_bestaetigung_fehlt"
			return v
		}
		switch m.state {
		case stateInit, stateFailsafe:
			v.Reason = "initialisierung"
			if m.state == stateFailsafe {
				v.Reason = "failsafe"
			}
			if fallback >= 0 {
				w := float64(fallback)
				v.Valid, v.Active, v.Fallback, v.LimitW = true, true, true, &w
			}
		case stateLimited:
			if d.limit.Received.IsZero() || !d.limit.Data.IsActive {
				v.Reason = "warte_auf_limit"
				break
			}
			w := math.Abs(d.limit.Data.Value)
			v.Valid, v.Active, v.LimitW, v.Reason = true, true, &w, "eebus"
		case stateUnlimitedControlled, stateUnlimitedAutonomous:
			// Do not publish a release while a real SPINE active flag is
			// still awaiting local deactivation.
			if d.wireAttached && d.deactivate {
				v.Reason = "spine_sync_ausstehend"
				break
			}
			v.Valid, v.Reason = true, "freigabe_kontrolliert"
			if m.state == stateUnlimitedAutonomous {
				v.Reason = "freigabe_autonom"
			}
		}
	}
	return v
}
