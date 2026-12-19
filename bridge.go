package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"math"
	"sync"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/service"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	cslpc "github.com/evcc-io/eebus-go/usecases/cs/lpc"
	cslpp "github.com/evcc-io/eebus-go/usecases/cs/lpp"
	shipapi "github.com/evcc-io/ship-go/api"
	"github.com/evcc-io/ship-go/logging"
	"github.com/evcc-io/ship-go/mdns"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type bridge struct {
	lastJournalInstruction time.Time
	journal                *journal
	cfg                    config
	ski                    string
	mu                     sync.Mutex
	connected              bool
	wireMu                 sync.Mutex
	lastEvaluation         time.Time
	lpc, lpp               directionControl
	pairState              string
	discovered             []shipapi.RemoteMdnsService
	shipStatus             string
	mqttStatus             string
	emsStatus              string
	ems                    [len(emsFields)]emsValue
	lines                  []string
	ship                   *service.Service
	csLPC                  ucapi.CsLPCInterface
	csLPP                  ucapi.CsLPPInterface
}

func (b *bridge) report(format string, args ...any) {
	line := fmt.Sprintf(format, args...)
	log.Print(line)
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.lines) >= 500 {
		b.lines = b.lines[1:]
	}
	b.lines = append(b.lines, time.Now().Format(time.RFC3339)+" "+line)
}

type shipLogger struct {
	logging.NoLogging
	b *bridge
}

func (l shipLogger) Error(args ...any)                 { l.b.report("EEBUS: %s", fmt.Sprint(args...)) }
func (l shipLogger) Errorf(format string, args ...any) { l.b.report("EEBUS: "+format, args...) }

func (b *bridge) prepareSHIP(certificate tls.Certificate) error {
	c := b.cfg
	if !c.fallbackConfigured() {
		return errors.New("Ersatzwerte für Bezug und Einspeisung festlegen")
	}
	wire, err := api.NewConfiguration("EEBUSBridge", "EEBUSBridge", "LoxBerryHEMS", b.ski[:12],
		[]shipapi.DeviceCategoryType{shipapi.DeviceCategoryTypeEnergyManagementSystem},
		model.DeviceTypeTypeEnergyManagementSystem, []model.EntityTypeType{model.EntityTypeTypeCEM},
		c.ShipPort, certificate, 4*time.Second, nil, nil)
	if err != nil {
		return err
	}
	wire.SetInterfaces([]string{c.Interface})
	wire.SetMdnsProviderSelection(mdns.MdnsProviderSelectionGoZeroConfOnly)
	b.ship = service.NewService(wire, b)
	b.ship.SetLogging(&shipLogger{b: b})
	if err := b.ship.Setup(); err != nil {
		return err
	}
	entity := b.ship.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	b.csLPC = cslpc.NewLPC(entity, b.onLPC)
	b.csLPP = cslpp.NewLPP(entity, b.onLPP)
	if err := b.ship.AddUseCase(b.csLPC); err != nil {
		return err
	}
	if err := b.ship.AddUseCase(b.csLPP); err != nil {
		return err
	}
	if err := errors.Join(
		b.csLPC.SetConsumptionNominalMax(float64(c.NominalLPC)),
		b.csLPP.SetProductionNominalMax(float64(c.NominalLPP)),
		b.csLPC.SetConsumptionLimit(ucapi.LoadLimit{Value: float64(c.NominalLPC), IsChangeable: true}),
		b.csLPP.SetProductionLimit(ucapi.LoadLimit{Value: -float64(c.NominalLPP), IsChangeable: true}),
		b.csLPC.SetFailsafeConsumptionActivePowerLimit(float64(c.FallbackLPC), false),
		b.csLPP.SetFailsafeProductionActivePowerLimit(float64(c.FallbackLPP), false),
		b.csLPC.SetFailsafeDurationMinimum(time.Duration(c.FailsafeHours)*time.Hour, false),
		b.csLPP.SetFailsafeDurationMinimum(time.Duration(c.FailsafeHours)*time.Hour, false),
	); err != nil {
		return err
	}
	if c.PeerSKI != "" {
		b.ship.RegisterRemoteService(shipapi.NewServiceIdentity(c.PeerSKI, "", ""))
	}
	return nil
}

func (b *bridge) authorized(ski string) bool {
	return b.cfg.PeerSKI != "" && normalizeSKI(ski) == b.cfg.PeerSKI
}

func (b *bridge) onLPC(ski string, _ spineapi.DeviceRemoteInterface, _ spineapi.EntityRemoteInterface, event api.EventType) {
	switch event {
	case cslpc.LimitWriteApprovalRequired:
		b.wireMu.Lock()
		for counter, limit := range b.csLPC.PendingConsumptionLimits() {
			allow := b.beginApproval(ski, time.Now(), false, limit, b.csLPC.IsHeartbeatWithinDuration())
			b.csLPC.ApproveOrDenyConsumptionLimit(counter, allow, "Untrusted source, invalid limit or missing heartbeat")
		}
		b.wireMu.Unlock()
	case cslpc.ConfigurationWriteApprovalRequired:
		for counter := range b.csLPC.PendingDeviceConfigurations() {
			b.csLPC.ApproveOrDenyDeviceConfiguration(counter, false, "Local failsafe configuration is read-only")
		}
	case cslpc.DataUpdateHeartbeat:
		if b.csLPC.IsHeartbeatWithinDuration() {
			b.heartbeat(ski, time.Now(), false)
		}
	case cslpc.DataUpdateLimit:
		limit, err := b.csLPC.ConsumptionLimit()
		if err == nil {
			b.confirmLimit(ski, time.Now(), false, limit)
		}
	}
}

func (b *bridge) onLPP(ski string, _ spineapi.DeviceRemoteInterface, _ spineapi.EntityRemoteInterface, event api.EventType) {
	switch event {
	case cslpp.LimitWriteApprovalRequired:
		b.wireMu.Lock()
		for counter, limit := range b.csLPP.PendingProductionLimits() {
			allow := b.beginApproval(ski, time.Now(), true, limit, b.csLPP.IsHeartbeatWithinDuration())
			b.csLPP.ApproveOrDenyProductionLimit(counter, allow, "Untrusted source, invalid limit or missing heartbeat")
		}
		b.wireMu.Unlock()
	case cslpp.ConfigurationWriteApprovalRequired:
		for counter := range b.csLPP.PendingDeviceConfigurations() {
			b.csLPP.ApproveOrDenyDeviceConfiguration(counter, false, "Local failsafe configuration is read-only")
		}
	case cslpp.DataUpdateHeartbeat:
		if b.csLPP.IsHeartbeatWithinDuration() {
			b.heartbeat(ski, time.Now(), true)
		}
	case cslpp.DataUpdateLimit:
		limit, err := b.csLPP.ProductionLimit()
		if err == nil {
			b.confirmLimit(ski, time.Now(), true, limit)
		}
	}
}

// startControl is called once, after successful SHIP startup.
func (b *bridge) startControl(now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now = b.evaluationTimeLocked(now)
	duration := time.Duration(b.cfg.FailsafeHours) * time.Hour
	b.lpc = directionControl{machine: newLimitStateMachine(now, duration), wireAttached: b.ship != nil}
	b.lpp = directionControl{machine: newLimitStateMachine(now, duration), wireAttached: b.ship != nil}
}

// Calls from different goroutines may acquire b.mu in a different order than
// their timestamps. Never move a machine's clock backwards.
func (b *bridge) evaluationTimeLocked(now time.Time) time.Time {
	if now.Before(b.lastEvaluation) {
		return b.lastEvaluation
	}
	b.lastEvaluation = now
	return now
}

func (b *bridge) directionLocked(production bool) *directionControl {
	if production {
		return &b.lpp
	}
	return &b.lpc
}

func (b *bridge) heartbeat(ski string, now time.Time, production bool) {
	if !b.authorized(ski) {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	d := b.directionLocked(production)
	if b.connected && d.machine != nil {
		now = b.evaluationTimeLocked(now)
		d.tick(now)
		d.machine.heartbeat(now)
		d.sessionHeartbeat = true
	}
}

// Only a well-formed limit from the configured peer, following a valid
// heartbeat, can reach SPINE write approval. Malformed or unauthorized writes
// must never release a previous limit.
func (b *bridge) beginApproval(ski string, now time.Time, production bool, limit ucapi.LoadLimit, nativeHeartbeat bool) bool {
	if !b.authorized(ski) || !nativeHeartbeat || !limitAcceptable(limit, production) {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	d := b.directionLocked(production)
	now = b.evaluationTimeLocked(now)
	d.tick(now)
	if !b.cfg.Enabled || !b.connected || d.machine == nil || !d.sessionHeartbeat ||
		d.awaitingUpdate || !d.machine.canEvaluateLimit(now) {
		return false
	}
	// The library publishes DataUpdateLimit for the approved write. Until it
	// has arrived, do not reconcile the library's active flag.
	d.awaitingUpdate = true
	d.approvalAt = now
	d.pendingLimit = limit
	return true
}

// Called by the library after its SPINE write, not just on approval request.
func (b *bridge) confirmLimit(ski string, now time.Time, production bool, limit ucapi.LoadLimit) {
	b.acceptLimit(ski, now, production, limit, true)
}

// setLimit is also used by the local bridge tests, without a SPINE transport.
func (b *bridge) setLimit(ski string, now time.Time, production bool, limit ucapi.LoadLimit) {
	b.acceptLimit(ski, now, production, limit, false)
}

func (b *bridge) acceptLimit(ski string, now time.Time, production bool, limit ucapi.LoadLimit, requireApproval bool) {
	if !b.authorized(ski) || !limitAcceptable(limit, production) {
		return
	}
	b.mu.Lock()
	d := b.directionLocked(production)
	now = b.evaluationTimeLocked(now)
	d.tick(now)
	if requireApproval && !d.awaitingUpdate {
		b.mu.Unlock()
		return
	}
	if requireApproval && (limit.IsActive != d.pendingLimit.IsActive ||
		(limit.IsActive && (limit.Value != d.pendingLimit.Value || limit.Duration != d.pendingLimit.Duration))) {
		// A callback for a different instruction is not proof of this write.
		// Preserve the pending request until a matching callback or timeout.
		b.mu.Unlock()
		return
	}
	d.awaitingUpdate = false
	name := "LPC"
	if production {
		name = "LPP"
	}
	wasActive := d.machine != nil && d.machine.state == stateLimited
	if !b.cfg.Enabled || !b.connected || d.machine == nil || !d.sessionHeartbeat ||
		!d.machine.applyLimit(now, limit.IsActive, true, limit.Duration) {
		if requireApproval {
			d.confirmationLost = true
			d.deactivate = true
		}
		b.mu.Unlock()
		b.report("%s nicht übernommen: kein gültiger Heartbeat oder keine aktive Sitzung", name)
		return
	}
	d.deactivate = false
	d.confirmationLost = false
	netBefore, powerBefore := b.ems[emsNetIndex], b.ems[emsPowerIndex]
	d.limit = receivedLimit{Data: limit, Received: now, Until: d.machine.limitExpires}
	until := d.limit.Until
	if limit.IsActive {
		b.lastJournalInstruction = now
	}
	b.mu.Unlock()
	if b.journal != nil {
		status := "freigegeben"
		if limit.IsActive {
			status = "aktiv"
		}
		b.journal.append(journalRecord{at: now, direction: name, event: "eebus_vorgabe",
			watts: csvWatts(math.Abs(limit.Value)), state: status, until: until, peer: ski})
		if limit.IsActive && !wasActive {
			b.journal.sample(now, "netzleistung_vor_vorgabe", name, netBefore, time.Time{})
			b.journal.sample(now, "ems_leistung_vor_vorgabe", name, powerBefore, time.Time{})
		}
	}
	b.report("%s empfangen: %g W (SPINE), aktiv=%t, Dauer=%s", name, limit.Value, limit.IsActive, limit.Duration)
}

func (b *bridge) state(now time.Time) snapshot {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.stateLocked(now)
}

func (b *bridge) stateLocked(now time.Time) snapshot {
	now = b.evaluationTimeLocked(now)
	b.lpc.tick(now)
	b.lpp.tick(now)
	lpc := b.lpc.view(b.cfg, now, b.connected, b.cfg.FallbackLPC)
	lpp := b.lpp.view(b.cfg, now, b.connected, b.cfg.FallbackLPP)
	return snapshot{Available: true, Connected: b.connected, CommunicationOK: lpc.CommunicationOK && lpp.CommunicationOK,
		PeerSKI: b.cfg.PeerSKI, Sampled: now.UTC(), LPC: lpc, LPP: lpp}
}

// Reconcile the SPINE active flag after a local timeout. The library must not
// advertise an active Energy Guard instruction in INIT/FAILSAFE/unlimited.
// wireMu serializes local writes with approval requests; b.mu is never held
// while calling the library (it can synchronously call back into the bridge).
func (b *bridge) reconcileSPINE(production bool) {
	b.wireMu.Lock()
	defer b.wireMu.Unlock()
	b.mu.Lock()
	d := b.directionLocked(production)
	d.tick(b.evaluationTimeLocked(time.Now()))
	needed := d.deactivate && !d.awaitingUpdate && d.machine != nil && d.machine.state != stateLimited
	b.mu.Unlock()
	if !needed {
		return
	}
	var limit ucapi.LoadLimit
	var err error
	if production {
		limit, err = b.csLPP.ProductionLimit()
	} else {
		limit, err = b.csLPC.ConsumptionLimit()
	}
	if err == nil && limit.IsActive {
		limit.IsActive = false
		limit.IsChangeable = true
		limit.Duration = 0
		if production {
			err = b.csLPP.SetProductionLimit(limit)
		} else {
			err = b.csLPC.SetConsumptionLimit(limit)
		}
	}
	if err == nil {
		if production {
			limit, err = b.csLPP.ProductionLimit()
		} else {
			limit, err = b.csLPC.ConsumptionLimit()
		}
	}
	if err != nil || limit.IsActive {
		// Keep the flag pending for retry on the next service tick.
		return
	}
	b.mu.Lock()
	d.deactivate = false
	b.mu.Unlock()
}

func (b *bridge) RemoteServiceConnected(_ api.ServiceInterface, identity shipapi.ServiceIdentity) {
	if !b.authorized(identity.SKI) {
		return
	}
	b.mu.Lock()
	if !b.connected {
		b.lpc.endSession()
		b.lpp.endSession()
	}
	b.connected = true
	b.mu.Unlock()
	b.report("SHIP verbunden: %s", identity.SKI)
}

func (b *bridge) RemoteServiceDisconnected(_ api.ServiceInterface, identity shipapi.ServiceIdentity) {
	if !b.authorized(identity.SKI) {
		return
	}
	b.mu.Lock()
	wasConnected := b.connected
	b.connected = false
	b.lpc.endSession()
	b.lpp.endSession()
	b.mu.Unlock()
	if wasConnected {
		if b.journal != nil {
			b.journal.append(journalRecord{at: time.Now(), event: "ship_getrennt", peer: identity.SKI})
		}
		b.report("SHIP getrennt: %s", identity.SKI)
	}
}

func (b *bridge) VisibleRemoteMdnsServicesUpdated(_ api.ServiceInterface, entries []shipapi.RemoteMdnsService) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.discovered = append([]shipapi.RemoteMdnsService(nil), entries...)
}

func (b *bridge) ServicePairingDetailUpdate(identity shipapi.ServiceIdentity, detail *shipapi.ConnectionStateDetail) {
	if !b.authorized(identity.SKI) || detail == nil {
		return
	}
	labels := [...]string{"Ausstehend", "Warteschlange", "Verbindungsaufbau", "Anfrage empfangen", "Aushandlung", "Gegenseitig vertraut", "PIN", "Verbunden", "Gegenstelle verweigert Vertrauen", "Fehler beim SHIP-Handshake"}
	state := detail.State()
	if state >= shipapi.ConnectionState(len(labels)) {
		return
	}
	label := labels[state]
	b.mu.Lock()
	changed := b.pairState != label
	b.pairState = label
	b.mu.Unlock()
	if changed {
		b.report("SHIP-Kopplung: %s", label)
	}
}

func (b *bridge) ServiceUpdated(shipapi.ServiceIdentity)                                        {}
func (b *bridge) ServiceAutoTrusted(api.ServiceInterface, shipapi.ServiceIdentity)              {}
func (b *bridge) ServiceAutoTrustFailed(api.ServiceInterface, shipapi.ServiceIdentity, error)   {}
func (b *bridge) ServiceAutoTrustRemoved(api.ServiceInterface, shipapi.ServiceIdentity, string) {}
