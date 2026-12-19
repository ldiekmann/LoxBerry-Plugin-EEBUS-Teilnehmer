package main

import (
	"crypto/tls"
	"testing"
	"time"

	ucapi "github.com/evcc-io/eebus-go/usecases/api"
)

func TestLimitBeforeFirstHeartbeat(t *testing.T) {
	now := time.Now()
	cfg := defaults()
	cfg.Enabled = true
	cfg.PeerSKI = "0123456789abcdef0123456789abcdef01234567"
	cfg.FallbackLPC, cfg.FallbackLPP = 4200, 0
	b := &bridge{cfg: cfg, connected: true}
	b.startControl(now)
	limit := ucapi.LoadLimit{Value: 3000, IsActive: true, Duration: time.Minute}
	if b.beginApproval(cfg.PeerSKI, now, false, limit, true) {
		t.Fatal("write approved before first bridge heartbeat")
	}
	b.setLimit(cfg.PeerSKI, now, false, limit)
	state := b.state(now)
	if state.LPC.Received != nil || !state.LPC.Fallback || effectiveWatts(state.LPC) != "4200" {
		t.Fatalf("limit became effective without heartbeat: %+v", state)
	}
	b.heartbeat(cfg.PeerSKI, now.Add(time.Second), false)
	state = b.state(now.Add(time.Second))
	if !state.LPC.Fallback || state.CommunicationOK || !state.LPC.CommunicationOK || state.LPP.CommunicationOK {
		t.Fatalf("heartbeat resurrected old limit or validated LPP: %+v", state)
	}
	if b.beginApproval(cfg.PeerSKI, now.Add(2*time.Second), false, limit, false) {
		t.Fatal("write approved without native SPINE heartbeat")
	}
	if !b.beginApproval(cfg.PeerSKI, now.Add(2*time.Second), false, limit, true) {
		t.Fatal("fresh limit rejected after heartbeat")
	}
	b.confirmLimit(cfg.PeerSKI, now.Add(2*time.Second), false, limit)
	state = b.state(now.Add(2 * time.Second))
	if state.LPC.Fallback || effectiveWatts(state.LPC) != "3000" || state.LPC.OperatingState != stateLimited {
		t.Fatalf("fresh limit was not applied: %+v", state)
	}
	next := now.Add(3 * time.Second)
	if !b.beginApproval(cfg.PeerSKI, next, false, limit, true) ||
		b.beginApproval(cfg.PeerSKI, next, false, limit, true) {
		t.Fatal("overlapping unconfirmed write accepted")
	}
	got := b.state(next.Add(approvalCallbackTimeout)).LPC
	if got.Valid || effectiveWatts(got) != "-2" || got.Reason != "spine_bestaetigung_fehlt" {
		t.Fatalf("missing library confirmation incorrectly remained valid: %+v", got)
	}
}

func TestLimitWithoutDurationHasNoArtificialExpiry(t *testing.T) {
	now := time.Now()
	cfg := defaults()
	cfg.Enabled = true
	cfg.PeerSKI = "0123456789abcdef0123456789abcdef01234567"
	cfg.FallbackLPC, cfg.FallbackLPP = 4200, 0
	b := &bridge{cfg: cfg, connected: true}
	b.startControl(now)
	b.heartbeat(cfg.PeerSKI, now, false)
	b.setLimit(cfg.PeerSKI, now, false, ucapi.LoadLimit{Value: 3000, IsActive: true})
	for elapsed := time.Minute; elapsed <= 3*time.Hour; elapsed += time.Minute {
		b.heartbeat(cfg.PeerSKI, now.Add(elapsed), false)
	}
	got := b.state(now.Add(3 * time.Hour)).LPC
	if got.OperatingState != stateLimited || effectiveWatts(got) != "3000" || got.Expires != nil {
		t.Fatalf("limit without duration was artificially released: %+v", got)
	}
}

func TestMissingFallbackBlocksSHIPAndOutput(t *testing.T) {
	cfg := defaults()
	cfg.Enabled = true
	cfg.PeerSKI = "0123456789abcdef0123456789abcdef01234567"
	cfg.FallbackLPC = 4200
	b := &bridge{cfg: cfg}
	if err := b.prepareSHIP(tls.Certificate{}); err == nil {
		t.Fatal("SHIP started without explicit LPP fallback")
	}
	got := b.state(time.Now())
	if got.LPC.Valid || got.LPP.Valid || effectiveWatts(got.LPC) != "-2" || effectiveWatts(got.LPP) != "-2" {
		t.Fatalf("missing fallback became implicit release or 0 W: %+v", got)
	}
}
