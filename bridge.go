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
	lastLPCSignal          time.Time
	lastLPPSignal          time.Time
	lpc, lpp               receivedLimit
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
		b.csLPC.SetFailsafeConsumptionActivePowerLimit(float64(max(0, c.FallbackLPC)), false),
		b.csLPP.SetFailsafeProductionActivePowerLimit(float64(max(0, c.FallbackLPP)), false),
		b.csLPC.SetFailsafeDurationMinimum(2*time.Hour, false),
		b.csLPP.SetFailsafeDurationMinimum(2*time.Hour, false),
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
		for counter, limit := range b.csLPC.PendingConsumptionLimits() {
			b.csLPC.ApproveOrDenyConsumptionLimit(counter, b.authorized(ski) && limitAcceptable(limit, false), "Untrusted source or invalid LPC value")
		}
	case cslpc.ConfigurationWriteApprovalRequired:
		for counter := range b.csLPC.PendingDeviceConfigurations() {
			b.csLPC.ApproveOrDenyDeviceConfiguration(counter, false, "Local failsafe configuration is read-only")
		}
	case cslpc.DataUpdateHeartbeat:
		b.heartbeat(ski, time.Now(), false)
	case cslpc.DataUpdateLimit:
		limit, err := b.csLPC.ConsumptionLimit()
		if err == nil {
			b.setLimit(ski, time.Now(), false, limit)
		}
	}
}

func (b *bridge) onLPP(ski string, _ spineapi.DeviceRemoteInterface, _ spineapi.EntityRemoteInterface, event api.EventType) {
	switch event {
	case cslpp.LimitWriteApprovalRequired:
		for counter, limit := range b.csLPP.PendingProductionLimits() {
			b.csLPP.ApproveOrDenyProductionLimit(counter, b.authorized(ski) && limitAcceptable(limit, true), "Untrusted source or invalid LPP value")
		}
	case cslpp.ConfigurationWriteApprovalRequired:
		for counter := range b.csLPP.PendingDeviceConfigurations() {
			b.csLPP.ApproveOrDenyDeviceConfiguration(counter, false, "Local failsafe configuration is read-only")
		}
	case cslpp.DataUpdateHeartbeat:
		b.heartbeat(ski, time.Now(), true)
	case cslpp.DataUpdateLimit:
		limit, err := b.csLPP.ProductionLimit()
		if err == nil {
			b.setLimit(ski, time.Now(), true, limit)
		}
	}
}

func (b *bridge) heartbeat(ski string, now time.Time, production bool) {
	if !b.authorized(ski) {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.connected {
		signal, target := &b.lastLPCSignal, &b.lpc
		if production {
			signal, target = &b.lastLPPSignal, &b.lpp
		}
		if !signal.IsZero() && communicationReason(b.cfg, now, true, *signal) != "" {
			*target = receivedLimit{}
		}
		*signal = now
	}
}

func (b *bridge) setLimit(ski string, now time.Time, production bool, limit ucapi.LoadLimit) {
	if !b.authorized(ski) {
		return
	}
	b.mu.Lock()
	if !b.cfg.Enabled || !b.connected {
		b.mu.Unlock()
		return
	}
	target, name := &b.lpc, "LPC"
	if production {
		target, name = &b.lpp, "LPP"
	}
	if !limitAcceptable(limit, production) {
		*target = receivedLimit{}
		b.mu.Unlock()
		b.report("%s verworfen: ungültiger Leistungswert oder Zeitraum", name)
		return
	}
	netBefore, powerBefore := b.ems[emsNetIndex], b.ems[emsPowerIndex]
	wasActive := target.Data.IsActive && now.Before(target.Until)
	*target = recordLimit(now, limit, time.Duration(b.cfg.MaxLimitSeconds)*time.Second)
	until := target.Until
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

// communicationReasonLocked requires b.mu to be held.
func (b *bridge) communicationReasonLocked(now time.Time, production bool) string {
	signal := b.lastLPCSignal
	if production {
		signal = b.lastLPPSignal
	}

	if reason := communicationReason(b.cfg, now, b.connected, signal); reason != "" {
		return reason
	}

	if production {
		if b.csLPP != nil && !b.csLPP.IsHeartbeatWithinDuration() {
			return "lebenszeichen_ausgeblieben"
		}
	} else {
		if b.csLPC != nil && !b.csLPC.IsHeartbeatWithinDuration() {
			return "lebenszeichen_ausgeblieben"
		}
	}

	return ""
}

func (b *bridge) stateLocked(now time.Time) snapshot {
	lpcReason := b.communicationReasonLocked(now, false)
	lppReason := b.communicationReasonLocked(now, true)
	return snapshot{Available: true, Connected: b.connected, CommunicationOK: lpcReason == "" && lppReason == "",
		PeerSKI: b.cfg.PeerSKI, Sampled: now.UTC(),
		LPC: effectiveLimit(now, b.lpc, lpcReason, b.cfg.FallbackLPC),
		LPP: effectiveLimit(now, b.lpp, lppReason, b.cfg.FallbackLPP)}
}

func (b *bridge) RemoteServiceConnected(_ api.ServiceInterface, identity shipapi.ServiceIdentity) {
	if !b.authorized(identity.SKI) {
		return
	}
	b.mu.Lock()
	b.connected = true
	b.lastLPCSignal, b.lastLPPSignal = time.Time{}, time.Time{}
	b.lpc, b.lpp = receivedLimit{}, receivedLimit{}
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
	b.lastLPCSignal, b.lastLPPSignal = time.Time{}, time.Time{}
	b.lpc, b.lpp = receivedLimit{}, receivedLimit{}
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
