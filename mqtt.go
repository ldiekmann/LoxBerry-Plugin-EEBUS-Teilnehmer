package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const mqttAvailableTopic = "mqtt_Verfuegbar"

const (
	emsPrefix     = "loxone/eebus/ems/"
	emsNetIndex   = 4
	emsPowerIndex = 5
)

var emsFields = [...]struct{ topic, label string }{
	{"lpc_Bezugslimit_Sollwert", "LPC Bezugslimit · Sollwert"},
	{"lpc_Bezugslimit_Rueckmeldung", "LPC Bezugslimit · Rückmeldung"},
	{"lpp_Einspeiselimit_Sollwert", "LPP Einspeiselimit · Sollwert"},
	{"lpp_Einspeiselimit_Rueckmeldung", "LPP Einspeiselimit · Rückmeldung"},
	{"Netzleistung_Ist", "Netzleistung · Istwert"},
	{"Leistung_Ist", "EMS-Wirkleistung · Istwert"},
}

type emsValue struct {
	Watts    float64
	Received time.Time
}

type emsRow struct {
	Label string
	Value emsValue
}

func (b *bridge) receiveEMS(_ mqtt.Client, m mqtt.Message) {
	if m.Retained() || len(m.Payload()) > 64 {
		return
	}
	watts, err := strconv.ParseFloat(strings.TrimSpace(string(m.Payload())), 64)
	if err != nil || math.IsNaN(watts) || math.Abs(watts) > maxWatts {
		return
	}
	for i, field := range emsFields {
		if m.Topic() == emsPrefix+field.topic {
			b.mu.Lock()
			now := time.Now()
			b.ems[i] = emsValue{Watts: watts, Received: now}
			b.mu.Unlock()
			if b.journal != nil && i < emsNetIndex {
				direction := [...]string{"LPC", "LPC", "LPP", "LPP"}[i]
				event := [...]string{"ems_sollwert", "ems_rueckmeldung"}[i%2]
				b.journal.append(journalRecord{at: now, direction: direction, event: event,
					watts: csvWatts(watts), state: "empfangen", peer: b.cfg.PeerSKI})
			}
			return
		}
	}
}

func (b *bridge) subscribeEMS(client mqtt.Client) {
	topics := make(map[string]byte, len(emsFields))
	for _, field := range emsFields {
		topics[emsPrefix+field.topic] = 1
	}
	token := client.SubscribeMultiple(topics, b.receiveEMS)
	status := "Broker hat das Abonnement bestätigt"
	switch {
	case !token.WaitTimeout(3 * time.Second):
		status = "Abonnement ohne Broker-Bestätigung"
	case token.Error() != nil:
		status = "Abonnement fehlgeschlagen"
	default:
		if sub, ok := token.(*mqtt.SubscribeToken); ok {
			results := sub.Result()
			for topic := range topics {
				if qos, found := results[topic]; !found || qos > 1 {
					status = "Broker hat mindestens ein EMS-Topic abgelehnt"
					break
				}
			}
		}
	}
	b.mu.Lock()
	b.emsStatus = status
	b.mu.Unlock()
}

type publication struct {
	topic, payload string
	retained       bool
}

func effectiveWatts(limit limitView) string {
	switch {
	case !limit.Valid:
		return "-2"
	case !limit.Active:
		return "-1"
	default:
		// Floor positive fractional limits rather than increasing an allowed maximum.
		return strconv.FormatInt(int64(*limit.LimitW), 10)
	}
}

func bit(value bool) string {
	if value {
		return "1"
	}
	return "0"
}

func mqttOperatingState(state operatingState) string {
	if state == "" {
		return string(stateNotReady)
	}
	return string(state)
}

// Stable local numeric codes for PLC/EMS diagnostics, not SPINE protocol enums.
func operatingStateCode(state operatingState) string {
	switch state {
	case stateInit:
		return "1"
	case stateLimited:
		return "2"
	case stateUnlimitedControlled:
		return "3"
	case stateFailsafe:
		return "4"
	case stateUnlimitedAutonomous:
		return "5"
	default:
		return "0"
	}
}

func publications(state snapshot) []publication {
	data, _ := json.Marshal(state)
	return []publication{
		{"lpc_Bezugslimit", effectiveWatts(state.LPC), false},
		{"lpp_Einspeiselimit", effectiveWatts(state.LPP), false},
		{"lpc_ErsatzwertAktiv", bit(state.LPC.Fallback), false},
		{"lpp_ErsatzwertAktiv", bit(state.LPP.Fallback), false},
		{"lpc_Betriebszustand", mqttOperatingState(state.LPC.OperatingState), false},
		{"lpp_Betriebszustand", mqttOperatingState(state.LPP.OperatingState), false},
		{"lpc_Betriebszustand_Code", operatingStateCode(state.LPC.OperatingState), false},
		{"lpp_Betriebszustand_Code", operatingStateCode(state.LPP.OperatingState), false},
		{"lpc_Kommunikation_OK", bit(state.LPC.CommunicationOK), false},
		{"lpp_Kommunikation_OK", bit(state.LPP.CommunicationOK), false},
		{"ship_Verbunden", bit(state.Connected), false},
		{"eebus_Kommunikation_OK", bit(state.CommunicationOK), false},
		{"status", string(data), false},
		{mqttAvailableTopic, "1", true},
		{"lebenszeichen", strconv.FormatInt(state.Sampled.Unix()%3600, 10), false},
	}
}

func mqttOptions(c config, ski string) *mqtt.ClientOptions {
	return mqtt.NewClientOptions().AddBroker(c.Broker).
		SetClientID("lbeebus-"+ski[:12]).SetUsername(c.User).SetPassword(c.Password).
		SetTLSConfig(&tls.Config{MinVersion: tls.VersionTLS12}).
		SetProtocolVersion(4).SetCleanSession(true).SetAutoReconnect(true).SetConnectRetry(false).
		SetMaxIncomingPacketSize(16*1024).
		SetConnectTimeout(3*time.Second).SetWriteTimeout(3*time.Second).
		SetKeepAlive(10*time.Second).SetPingTimeout(3*time.Second).
		SetWill(c.Topic+"/"+mqttAvailableTopic, "0", 1, true)
}

func publishBatch(ctx context.Context, client mqtt.Client, prefix string, values []publication) error {
	// Publish the pulse only once all preceding messages have been acknowledged.
	for _, value := range values {
		if err := ctx.Err(); err != nil {
			return err
		}
		token := client.Publish(prefix+"/"+value.topic, 1, value.retained, value.payload)
		timeout := time.NewTimer(1200 * time.Millisecond)
		select {
		case <-ctx.Done():
			timeout.Stop()
			return ctx.Err()
		case <-timeout.C:
			return errors.New("MQTT-Publish-Timeout")
		case <-token.Done():
			timeout.Stop()
		}
		if err := token.Error(); err != nil {
			return err
		}
	}
	return nil
}

func (b *bridge) setMQTTStatus(value string) {
	b.mu.Lock()
	changed := b.mqttStatus != value
	b.mqttStatus = value
	b.mu.Unlock()
	if changed {
		b.report("MQTT: %s", value)
	}
}

func (b *bridge) runMQTT(ctx context.Context) {
	if b.cfg.Broker == "" {
		b.setMQTTStatus("Deaktiviert")
		return
	}
	client := mqtt.NewClient(mqttOptions(b.cfg, b.ski).SetOnConnectHandler(b.subscribeEMS))
	defer func() {
		if client.IsConnectionOpen() {
			token := client.Publish(b.cfg.Topic+"/"+mqttAvailableTopic, 1, true, "0")
			token.WaitTimeout(time.Second)
		}
		client.Disconnect(250)
	}()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	var next time.Time
	var last string
	var connectedBefore bool
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if !client.IsConnectionOpen() {
				connectedBefore = false
				if !client.IsConnected() {
					token := client.Connect()
					if !token.WaitTimeout(4*time.Second) || token.Error() != nil {
						b.setMQTTStatus("Broker nicht erreichbar oder Anmeldung abgelehnt")
					}
				} else {
					b.setMQTTStatus("Warte auf Wiederverbindung")
				}
				continue
			}
			now := time.Now()
			state := b.state(now)
			key := effectiveWatts(state.LPC) + "/" + state.LPC.Reason + "/" + effectiveWatts(state.LPP) + "/" + state.LPP.Reason +
				"/" + bit(state.Connected) + bit(state.CommunicationOK) + bit(state.LPC.CommunicationOK) + bit(state.LPP.CommunicationOK) +
				"/" + string(state.LPC.OperatingState) + "/" + string(state.LPP.OperatingState)
			if connectedBefore && key == last && now.Before(next) {
				continue
			}
			if err := publishBatch(ctx, client, b.cfg.Topic, publications(state)); err != nil {
				if ctx.Err() != nil {
					return
				}
				b.setMQTTStatus("Publikation fehlgeschlagen")
				connectedBefore = false
				continue
			}
			b.setMQTTStatus("Verbunden · Broker bestätigt Publikationen")
			connectedBefore, last, next = true, key, now.Add(5*time.Second)
		}
	}
}
