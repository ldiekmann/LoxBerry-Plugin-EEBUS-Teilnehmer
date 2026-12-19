package main

import (
	"testing"
	"time"

	ucapi "github.com/evcc-io/eebus-go/usecases/api"
)

func TestLimitBeforeFirstHeartbeat(t *testing.T) {
	now := time.Now()

	cfg := defaults()
	cfg.Enabled = true
	cfg.PeerSKI = "0123456789abcdef0123456789abcdef01234567"
	cfg.FallbackLPC = 4200

	b := &bridge{
		cfg:       cfg,
		connected: true,
	}

	b.setLimit(cfg.PeerSKI, now, false, ucapi.LoadLimit{
		Value:    3000,
		IsActive: true,
		Duration: time.Minute,
	})

	if b.lpc.Received.IsZero() {
		t.Fatal("limit was discarded before first heartbeat")
	}

	state := b.state(now)

	if state.CommunicationOK || !state.LPC.Fallback ||
		effectiveWatts(state.LPC) != "4200" {
		t.Fatalf("limit became effective without heartbeat: %+v", state)
	}

	b.heartbeat(cfg.PeerSKI, now.Add(time.Second), false)

	state = b.state(now.Add(time.Second))

	if state.LPC.Fallback ||
		effectiveWatts(state.LPC) != "3000" {
		t.Fatalf("stored limit was not activated: %+v", state)
	}

	if state.CommunicationOK {
		t.Fatal("LPC heartbeat incorrectly validated LPP communication")
	}
}
