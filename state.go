package main

import (
	"math"
	"time"

	ucapi "github.com/enbility/eebus-go/usecases/api"
)

type receivedLimit struct {
	Data     ucapi.LoadLimit
	Received time.Time
	Until    time.Time
}

type limitView struct {
	Valid      bool       `json:"gueltig"`
	Active     bool       `json:"aktiv"`
	Fallback   bool       `json:"ersatzwert_aktiv"`
	LimitW     *float64   `json:"grenze_w"`
	SPINEWatts *float64   `json:"spine_rohwert_w"`
	Received   *time.Time `json:"empfangen_am,omitempty"`
	Expires    *time.Time `json:"gueltig_bis,omitempty"`
	Reason     string     `json:"grund"`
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

func recordLimit(now time.Time, value ucapi.LoadLimit, maxAge time.Duration) receivedLimit {
	if value.Duration > 0 && value.Duration < maxAge {
		maxAge = value.Duration
	}
	return receivedLimit{Data: value, Received: now, Until: now.Add(maxAge)}
}

func communicationReason(c config, now time.Time, connected bool, lastSignal time.Time) string {
	switch {
	case !c.Enabled:
		return "deaktiviert"
	case c.PeerSKI == "":
		return "keine_gegenstelle"
	case !connected:
		return "getrennt"
	case !now.Before(lastSignal.Add(time.Duration(c.HeartbeatSeconds) * time.Second)):
		return "lebenszeichen_ausgeblieben"
	default:
		return ""
	}
}

func effectiveLimit(now time.Time, received receivedLimit, reason string, fallback int) limitView {
	view := limitView{}
	if !received.Received.IsZero() {
		view.Received, view.Expires = &received.Received, &received.Until
		raw := received.Data.Value
		view.SPINEWatts = &raw
	}
	if reason == "" {
		switch {
		case received.Received.IsZero():
			reason = "warte_auf_limit"
		case !now.Before(received.Until):
			reason = "limit_abgelaufen"
		default:
			view.Valid = true
			view.Active = received.Data.IsActive
			view.Reason = "eebus"
			if view.Active {
				watts := math.Abs(received.Data.Value)
				view.LimitW = &watts
			}
			return view
		}
	}
	view.Reason = reason
	if fallback >= 0 && reason != "deaktiviert" && reason != "keine_gegenstelle" {
		watts := float64(fallback)
		view.Valid, view.Active, view.Fallback = true, true, true
		view.LimitW = &watts
	}
	return view
}
