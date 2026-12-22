package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	mqttpackets "github.com/eclipse/paho.mqtt.golang/packets"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
)

func TestMQTTLoopback(t *testing.T) {
	if os.Getenv("EEBUS_TEST_NETWORK") != "1" {
		t.Skip("set EEBUS_TEST_NETWORK=1 to run the local MQTT session")
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	cfg := defaults()
	cfg.Broker = "tcp://" + listener.Addr().String()
	cfg.Topic = "test/eebus"
	cfg.User, cfg.Password = "tester", "fixture"
	cfg.Enabled, cfg.PeerSKI = true, strings.Repeat("b", 40)
	cfg.FallbackLPC, cfg.FallbackLPP = 4200, 0
	now := time.Now()
	j := &journal{path: filepath.Join(t.TempDir(), journalName)}
	b := &bridge{journal: j, cfg: cfg, ski: strings.Repeat("a", 40), connected: true}
	b.startControl(now)
	b.heartbeat(cfg.PeerSKI, now, false)
	b.heartbeat(cfg.PeerSKI, now, true)
	b.setLimit(cfg.PeerSKI, now, false, ucapi.LoadLimit{Value: 4200, IsActive: true})
	b.setLimit(cfg.PeerSKI, now, true, ucapi.LoadLimit{Value: -1250.75, IsActive: true})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	finished := make(chan error, 1)
	go func() { finished <- checkBroker(listener, cfg, cancel) }()
	done := make(chan struct{})
	go func() { defer close(done); b.runMQTT(ctx) }()
	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("MQTT session deadline")
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("MQTT client did not shut down")
	}
	rec := httptest.NewRecorder()
	newAdmin(b, "", make(chan struct{}), nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	html := rec.Body.String()
	for _, fragment := range []string{"EMS-Rückmeldungen", "1500 W", "-350 W", "Noch kein Wert empfangen", "</html>"} {
		if !strings.Contains(html, fragment) {
			t.Fatalf("EMS section missing %q", fragment)
		}
	}
	csvData, err := os.ReadFile(j.path)
	if err != nil || !strings.Contains(string(csvData), ",LPC,ems_rueckmeldung,1500,empfangen,") ||
		strings.Contains(string(csvData), "9999") || !strings.Contains(string(csvData), ",LPP,eebus_vorgabe,1250.75,aktiv,") {
		t.Fatalf("unexpected rule journal: %s (%v)", csvData, err)
	}
	if strings.Contains(html, "9999 W") {
		t.Fatal("retained or invalid message appeared as a current EMS value")
	}

}

func checkBroker(listener net.Listener, cfg config, cancel context.CancelFunc) error {
	conn, err := listener.Accept()
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(6 * time.Second))
	packet, err := mqttpackets.ReadPacket(conn)
	if err != nil {
		return err
	}
	hello, ok := packet.(*mqttpackets.ConnectPacket)
	if !ok || hello.Username != cfg.User || string(hello.Password) != cfg.Password ||
		hello.WillTopic != cfg.Topic+"/mqtt_Verfuegbar" || string(hello.WillMessage) != "0" || !hello.WillRetain {
		return errors.New("MQTT CONNECT credentials or Last Will did not match")
	}
	ack := mqttpackets.NewControlPacket(mqttpackets.Connack)
	if err := ack.Write(conn); err != nil {
		return err
	}
	data := make(map[string]string)
	for {
		packet, err := mqttpackets.ReadPacket(conn)
		if err != nil {
			return err
		}
		switch p := packet.(type) {
		case *mqttpackets.SubscribePacket:
			if len(p.Topics) != 6 {
				return fmt.Errorf("unexpected EMS subscriptions: %v", p.Topics)
			}
			expected := map[string]bool{
				"loxone/eebus/ems/lpc_Bezugslimit_Sollwert":        true,
				"loxone/eebus/ems/lpc_Bezugslimit_Rueckmeldung":    true,
				"loxone/eebus/ems/lpp_Einspeiselimit_Sollwert":     true,
				"loxone/eebus/ems/lpp_Einspeiselimit_Rueckmeldung": true,
				"loxone/eebus/ems/Leistung_Ist":                    true,
				"loxone/eebus/ems/Netzleistung_Ist":                true,
			}
			for _, topic := range p.Topics {
				if !expected[topic] {
					return fmt.Errorf("unexpected EMS subscription: %s", topic)
				}
				delete(expected, topic)
			}
			ack := mqttpackets.NewControlPacket(mqttpackets.Suback).(*mqttpackets.SubackPacket)
			ack.MessageID = p.MessageID
			ack.ReturnCodes = []byte{1, 1, 1, 1, 1, 1}
			if err := ack.Write(conn); err != nil {
				return err
			}
			for _, sample := range []publication{
				{"lpc_Bezugslimit_Rueckmeldung", "1500", false},
				{"Netzleistung_Ist", "-350", false},
				{"lpp_Einspeiselimit_Sollwert", "9999", true},
				{"Netzleistung_Ist", "NaN", false},
				{"Netzleistung_Ist", "10000001", false},
				{"Netzleistung_Ist", "-10000001", false},
			} {
				msg := mqttpackets.NewControlPacket(mqttpackets.Publish).(*mqttpackets.PublishPacket)
				msg.TopicName, msg.Payload, msg.Retain = emsPrefix+sample.topic, []byte(sample.payload), sample.retained
				if err := msg.Write(conn); err != nil {
					return err
				}
			}
		case *mqttpackets.PublishPacket:
			if p.Qos != 1 || p.Retain != (p.TopicName == cfg.Topic+"/mqtt_Verfuegbar") {
				return fmt.Errorf("wrong MQTT flags on %s", p.TopicName)
			}
			ack := mqttpackets.NewControlPacket(mqttpackets.Puback).(*mqttpackets.PubackPacket)
			ack.MessageID = p.MessageID
			if err := ack.Write(conn); err != nil {
				return err
			}
			data[p.TopicName] = string(p.Payload)
			if p.TopicName == cfg.Topic+"/lebenszeichen" {
				var state snapshot
				err := json.Unmarshal([]byte(data[cfg.Topic+"/status"]), &state)
				if err != nil || data[cfg.Topic+"/lpc_Bezugslimit"] != "4200" ||
					data[cfg.Topic+"/lpp_Einspeiselimit"] != "1250" ||
					data[cfg.Topic+"/mqtt_Verfuegbar"] != "1" || !state.LPP.Active || *state.LPP.SPINEWatts != -1250.75 {
					return fmt.Errorf("unexpected broker payloads: %v", data)
				}
				if len(data) != 15 || data[cfg.Topic+"/lpc_Betriebszustand"] != "LIMITED" ||
					data[cfg.Topic+"/lpp_Betriebszustand"] != "LIMITED" || data[cfg.Topic+"/lpc_ErsatzwertAktiv"] != "0" ||
					data[cfg.Topic+"/lpp_ErsatzwertAktiv"] != "0" || data[cfg.Topic+"/ship_Verbunden"] != "1" ||
					data[cfg.Topic+"/eebus_Kommunikation_OK"] != "1" ||
					data[cfg.Topic+"/lpc_Betriebszustand_Code"] != "2" || data[cfg.Topic+"/lpp_Betriebszustand_Code"] != "2" ||
					data[cfg.Topic+"/lpc_Kommunikation_OK"] != "1" || data[cfg.Topic+"/lpp_Kommunikation_OK"] != "1" {
					return fmt.Errorf("unexpected MQTT topics: %v", data)
				}
				var fields map[string]json.RawMessage
				if err := json.Unmarshal([]byte(data[cfg.Topic+"/status"]), &fields); err != nil {
					return err
				}
				if len(fields) != 7 || fields["mqtt_verfuegbar"] == nil || fields["ship_verbunden"] == nil ||
					fields["eebus_kommunikation_ok"] == nil || fields["gegenstelle_ski"] == nil ||
					fields["zeitstempel"] == nil || fields["bezug"] == nil || fields["einspeisung"] == nil {
					return fmt.Errorf("unexpected JSON status fields: %v", fields)
				}
				cancel()
			}
		case *mqttpackets.DisconnectPacket:
			if data[cfg.Topic+"/mqtt_Verfuegbar"] != "0" {
				return errors.New("graceful shutdown did not mark offline")
			}
			return nil
		default:
			return fmt.Errorf("unexpected MQTT packet type %T", p)
		}
	}
}

func TestMQTTStateCodesAndIndependentCommunication(t *testing.T) {
	for _, tc := range []struct {
		state operatingState
		code  string
	}{
		{stateNotReady, "0"}, {stateInit, "1"}, {stateLimited, "2"},
		{stateUnlimitedControlled, "3"}, {stateFailsafe, "4"},
		{stateUnlimitedAutonomous, "5"}, {"", "0"},
	} {
		if got := operatingStateCode(tc.state); got != tc.code {
			t.Fatalf("state %q: got %q, want %q", tc.state, got, tc.code)
		}
	}
	now := time.Now()
	cfg := defaults()
	b := &bridge{cfg: cfg}
	got := b.state(now)
	if got.LPC.OperatingState != stateNotReady || got.LPP.OperatingState != stateNotReady {
		t.Fatalf("JSON and MQTT disagree before readiness: %+v", got)
	}
	cfg.Enabled, cfg.PeerSKI = true, strings.Repeat("b", 40)
	cfg.FallbackLPC, cfg.FallbackLPP = 4200, 0
	b = &bridge{cfg: cfg, connected: true}
	b.startControl(now)
	b.heartbeat(cfg.PeerSKI, now, false)
	b.setLimit(cfg.PeerSKI, now, false, ucapi.LoadLimit{Value: 0, IsActive: true})
	data := make(map[string]string)
	for _, p := range publications(b.state(now)) {
		data[p.topic] = p.payload
	}
	if data["lpc_Bezugslimit"] != "0" || data["lpp_Einspeiselimit"] != "0" ||
		data["lpc_Betriebszustand_Code"] != "2" || data["lpp_Betriebszustand_Code"] != "1" ||
		data["lpc_ErsatzwertAktiv"] != "0" || data["lpp_ErsatzwertAktiv"] != "1" ||
		data["lpc_Kommunikation_OK"] != "1" || data["lpp_Kommunikation_OK"] != "0" ||
		data["eebus_Kommunikation_OK"] != "0" {
		t.Fatalf("unexpected independent direction status: %v", data)
	}
}
