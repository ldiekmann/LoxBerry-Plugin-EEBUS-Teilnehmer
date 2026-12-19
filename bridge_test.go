package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/service"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	eglpc "github.com/evcc-io/eebus-go/usecases/eg/lpc"
	eglpp "github.com/evcc-io/eebus-go/usecases/eg/lpp"
	shipapi "github.com/evcc-io/ship-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

func TestIdentityAndConfigPersist(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "identity.pem")
	_, first, err := loadIdentity(path)
	if err != nil || len(first) != 40 {
		t.Fatalf("first identity: %q, %v", first, err)
	}
	_, second, err := loadIdentity(path)
	if err != nil || first != second {
		t.Fatalf("identity changed: %q, %v", second, err)
	}
	cfg := defaults()
	cfg.PeerSKI = first
	cfg.Password = "private-test-value"
	cfgPath := filepath.Join(dir, "bridge.json")
	if err := saveConfig(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	got, err := loadConfig(cfgPath)
	if err != nil || got != cfg {
		t.Fatalf("config did not persist: %v", err)
	}
	for _, name := range []string{path, cfgPath} {
		fi, err := os.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != 0600 {
			t.Fatalf("%s: mode = %v", name, fi.Mode().Perm())
		}
	}
}

func TestLimitLifecycle(t *testing.T) {
	now := time.Now()
	cfg := defaults()
	cfg.Enabled = true
	cfg.PeerSKI = "0123456789abcdef0123456789abcdef01234567"
	cfg.HeartbeatSeconds = 10
	cfg.FallbackLPP = 400
	b := &bridge{cfg: cfg, connected: true, lastLPCSignal: now, lastLPPSignal: now}
	b.setLimit("unknown", now, false, ucapi.LoadLimit{Value: 1, IsActive: true})
	if got := effectiveWatts(b.state(now).LPC); got != "-2" {
		t.Fatalf("untrusted source was accepted: %s", got)
	}
	b.setLimit(cfg.PeerSKI, now, false, ucapi.LoadLimit{Value: 4200, IsActive: true, Duration: 2 * time.Second})
	b.setLimit(cfg.PeerSKI, now, true, ucapi.LoadLimit{Value: 0, IsActive: true})
	state := b.state(now.Add(time.Second))
	if effectiveWatts(state.LPC) != "4200" || effectiveWatts(state.LPP) != "0" {
		t.Fatalf("unexpected active limit: %+v", state)
	}
	state = b.state(now.Add(2 * time.Second))
	if state.LPC.Reason != "limit_abgelaufen" || effectiveWatts(state.LPC) != "-2" {
		t.Fatalf("limit did not expire: %+v", state.LPC)
	}
	state = b.state(now.Add(11 * time.Second))
	if state.CommunicationOK || state.LPP.Reason != "lebenszeichen_ausgeblieben" || effectiveWatts(state.LPP) != "400" {
		t.Fatalf("unexpected timeout: %+v", state)
	}
	b.heartbeat(cfg.PeerSKI, now.Add(12*time.Second), false)
	b.heartbeat(cfg.PeerSKI, now.Add(12*time.Second), true)
	state = b.state(now.Add(12 * time.Second))
	if !state.CommunicationOK || !state.LPP.Fallback || state.LPP.Reason != "warte_auf_limit" {
		t.Fatalf("stale limit resurrected: %+v", state)
	}
	b.setLimit(cfg.PeerSKI, now.Add(13*time.Second), true, ucapi.LoadLimit{Value: -1200, IsActive: false})
	if got := effectiveWatts(b.state(now.Add(13 * time.Second)).LPP); got != "-1" {
		t.Fatalf("explicit release was not preserved: %s", got)
	}
	b.RemoteServiceDisconnected(nil, shipapi.NewServiceIdentity(cfg.PeerSKI, "", ""))
	if got := b.state(now.Add(14 * time.Second)); !got.LPP.Fallback || got.LPP.Reason != "getrennt" {
		t.Fatalf("unexpected disconnect state: %+v", got)
	}
}

type spineWire chan []byte

func (w spineWire) WriteShipMessageWithPayload(data []byte) { w <- append([]byte(nil), data...) }

type egActor struct{ api.ServiceReaderInterface }

func TestSPINELimitsFromGridGuard(t *testing.T) {
	root := t.TempDir()
	emsCert, emsSKI, err := loadIdentity(filepath.Join(root, "ems.pem"))
	if err != nil {
		t.Fatal(err)
	}
	egCert, egSKI, err := loadIdentity(filepath.Join(root, "eg.pem"))
	if err != nil {
		t.Fatal(err)
	}

	cfg := defaults()
	cfg.Enabled, cfg.PeerSKI, cfg.Interface = true, egSKI, "unused-in-memory"
	b := &bridge{cfg: cfg, ski: emsSKI}
	if err := b.prepareSHIP(emsCert); err != nil {
		t.Fatal(err)
	}
	b.RemoteServiceConnected(b.ship, shipapi.NewServiceIdentity(egSKI, "", ""))

	wire, err := api.NewConfiguration("Test", "Test", "GridGuard", "1",
		[]shipapi.DeviceCategoryType{shipapi.DeviceCategoryTypeGridConnectionHub},
		model.DeviceTypeTypeElectricitySupplySystem, []model.EntityTypeType{model.EntityTypeTypeGridGuard},
		4713, egCert, 4*time.Second, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	eg := service.NewService(wire, egActor{})
	if err := eg.Setup(); err != nil {
		t.Fatal(err)
	}
	egEntity := eg.LocalDevice().EntityForType(model.EntityTypeTypeGridGuard)
	ready := make(chan spineapi.EntityRemoteInterface, 16)
	lp := eglpc.NewLPC(egEntity, func(_ string, _ spineapi.DeviceRemoteInterface, remote spineapi.EntityRemoteInterface, event api.EventType) {
		if event == eglpc.UseCaseSupportUpdate {
			ready <- remote
		}
	})
	ls := eglpp.NewLPP(egEntity, nil)
	if err := eg.AddUseCase(lp); err != nil {
		t.Fatal(err)
	}
	if err := eg.AddUseCase(ls); err != nil {
		t.Fatal(err)
	}

	egToEms, emsToEg := make(spineWire, 512), make(spineWire, 512)
	emsR := b.ship.LocalDevice().SetupRemoteDevice(egSKI, emsToEg)
	egR := eg.LocalDevice().SetupRemoteDevice(emsSKI, egToEms)
	done := make(chan struct{})
	t.Cleanup(func() { close(done) })
	forward := func(w spineWire, to shipapi.ShipConnectionDataReaderInterface) {
		for {
			select {
			case <-done:
				return
			case data := <-w:
				to.HandleShipPayloadMessage(data)
			}
		}
	}
	go forward(egToEms, emsR)
	go forward(emsToEg, egR)

	var remote spineapi.EntityRemoteInterface
	select {
	case remote = <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("CEM use cases were not discovered")
	}
	// Wait for an actual SPINE heartbeat before sending limits.
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if b.state(time.Now()).CommunicationOK &&
			b.csLPC.IsHeartbeatWithinDuration() &&
			b.csLPP.IsHeartbeatWithinDuration() {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no SPINE heartbeat received from GridGuard")
		}
	}

	results := make(chan model.ResultDataType, 2)
	ack := func(result model.ResultDataType, _ model.MsgCounterType) { results <- result }
	write := func(fn func(spineapi.EntityRemoteInterface, ucapi.LoadLimit, func(model.ResultDataType, model.MsgCounterType)) (*model.MsgCounterType, error), value float64) {
		t.Helper()
		deadline := time.Now().Add(4 * time.Second)
		for {
			_, err := fn(remote, ucapi.LoadLimit{Value: value, IsActive: true, Duration: 60 * time.Second}, ack)
			if err == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal(err)
			}
			time.Sleep(25 * time.Millisecond)
		}
		select {
		case result := <-results:
			if result.ErrorNumber == nil || *result.ErrorNumber != model.ErrorNumberTypeNoError {
				t.Fatal(fmt.Sprintf("limit %v rejected: %+v", value, result))
			}
		case <-time.After(time.Second):
			t.Fatal("missing SPINE ack")
		}
	}
	write(lp.WriteConsumptionLimit, 4200)
	write(ls.WriteProductionLimit, -1250)
	for deadline := time.Now().Add(time.Second); ; time.Sleep(10 * time.Millisecond) {
		got := b.state(time.Now())
		if effectiveWatts(got.LPC) == "4200" && effectiveWatts(got.LPP) == "1250" {
			if *got.LPP.SPINEWatts != -1250 || got.LPC.Expires == nil || got.LPP.Expires == nil {
				t.Fatalf("lost sign or validity: %+v", got)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("limits missing after acknowledgement: %+v", got)
		}
	}
}
