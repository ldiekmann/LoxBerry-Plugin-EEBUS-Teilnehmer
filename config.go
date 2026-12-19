package main

import (
	"crypto/ecdsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/evcc-io/ship-go/cert"
)

const maxWatts = 10000000
const maxHeartbeatSeconds = 120
const version = "0.1.12-beta"

type config struct {
	Enabled          bool
	Interface        string
	ShipPort         int
	PeerSKI          string
	NominalLPC       int
	NominalLPP       int
	HeartbeatSeconds int
	MaxLimitSeconds  int
	FallbackLPC      int
	FallbackLPP      int
	Broker           string
	Topic            string
	User             string
	Password         string
}

func defaults() config {
	return config{ShipPort: 4712, NominalLPC: 32000, NominalLPP: 10000,
		HeartbeatSeconds: maxHeartbeatSeconds, MaxLimitSeconds: 7200, FallbackLPC: -1,
		FallbackLPP: -1, Topic: "eebus"}
}

func normalizeSKI(s string) string {
	return strings.ToLower(strings.NewReplacer(":", "", "-", "", " ", "").Replace(strings.TrimSpace(s)))
}

var topicPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+(/[a-zA-Z0-9_-]+)*$`)

func (c config) validate() error {
	switch {
	case c.Enabled && c.Interface == "":
		return errors.New("Für EEBUS eine vorhandene Netzwerkschnittstelle auswählen.")
	case c.ShipPort < 1024 || c.ShipPort > 65535:
		return errors.New("SHIP-Port muss zwischen 1024 und 65535 liegen.")
	case c.PeerSKI != "":
		raw, err := hex.DecodeString(c.PeerSKI)
		if err != nil || len(raw) != 20 {
			return errors.New("SKI muss aus 40 Hexadezimalzeichen bestehen.")
		}
	}
	if c.NominalLPC < 1 || c.NominalLPP < 1 || c.NominalLPC > maxWatts || c.NominalLPP > maxWatts {
		return errors.New("Nennleistungen müssen zwischen 1 und 10.000.000 W liegen.")
	}
	if c.HeartbeatSeconds < 10 || c.HeartbeatSeconds > maxHeartbeatSeconds || c.MaxLimitSeconds < 10 || c.MaxLimitSeconds > 86400 {
		return errors.New("Heartbeat-Timeout 10–120 s. Maximale Limitgültigkeit 10–86400 s.")
	}
	if c.FallbackLPC < -1 || c.FallbackLPC > c.NominalLPC || c.FallbackLPP < -1 || c.FallbackLPP > c.NominalLPP {
		return errors.New("Ersatzwerte müssen zwischen 0 W und der jeweiligen Nennleistung liegen. -1 deaktiviert den Ersatzwert.")
	}
	if len(c.Topic) > 160 || !topicPattern.MatchString(c.Topic) {
		return errors.New("Topic-Präfix: Buchstaben, Ziffern, Bindestrich, Unterstrich und Schrägstrich zwischen Segmenten.")
	}
	if c.Broker != "" {
		u, err := url.Parse(c.Broker)
		if err != nil || (u.Scheme != "tcp" && u.Scheme != "ssl") || u.Hostname() == "" || u.User != nil ||
			u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
			return errors.New("Broker als tcp://host:port oder ssl://host:port eingeben.")
		}
		port, err := strconv.Atoi(u.Port())
		if err != nil || port < 1 || port > 65535 {
			return errors.New("Broker-Port explizit angeben.")
		}
	}
	return nil
}

func loadConfig(path string) (config, error) {
	c := defaults()
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return c, err
	}
	// Keep configurations from older plugin versions compatible.
	if c.HeartbeatSeconds > maxHeartbeatSeconds {
		c.HeartbeatSeconds = maxHeartbeatSeconds
	}
	return c, c.validate()
}

func saveConfig(path string, c config) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return writePrivate(path, append(data, '\n'))
}

// Replace the complete file so a reader always sees one committed version.
func writePrivate(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".eebus-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func loadIdentity(path string) (tls.Certificate, string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		certificate, err := cert.CreateCertificate("EEBUS Bridge", "EEBUS Bridge", "DE", "LoxBerry HEMS")
		if err != nil {
			return tls.Certificate{}, "", err
		}
		key, err := x509.MarshalECPrivateKey(certificate.PrivateKey.(*ecdsa.PrivateKey))
		if err != nil {
			return tls.Certificate{}, "", err
		}
		data = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificate.Certificate[0]})
		data = append(data, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: key})...)
		if err := writePrivate(path, data); err != nil {
			return tls.Certificate{}, "", err
		}
	} else if err != nil {
		return tls.Certificate{}, "", err
	}
	if err := os.Chmod(path, 0600); err != nil {
		return tls.Certificate{}, "", err
	}
	certificate, err := tls.X509KeyPair(data, data)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	ski, err := cert.SkiFromCertificate(certificate.Leaf)
	return certificate, ski, err
}

type netChoice struct {
	Name string
	Info string
}

func interfaces() []netChoice {
	var choices []netChoice
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		info := []string{"inaktiv"}
		if iface.Flags&net.FlagUp != 0 {
			info[0] = "aktiv"
		}
		if iface.Flags&net.FlagMulticast == 0 {
			info = append(info, "ohne Multicast")
		}
		for _, addr := range addrs {
			info = append(info, addr.String())
		}
		choices = append(choices, netChoice{iface.Name, strings.Join(info, ", ")})
	}
	return choices
}

func checkInterface(name string) error {
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return fmt.Errorf("Schnittstelle %q fehlt", name)
	}
	if iface.Flags&(net.FlagUp|net.FlagMulticast) != net.FlagUp|net.FlagMulticast || iface.Flags&net.FlagLoopback != 0 {
		return fmt.Errorf("Schnittstelle %q benötigt Link und Multicast", name)
	}
	addrs, err := iface.Addrs()
	if err != nil || len(addrs) == 0 {
		return fmt.Errorf("Schnittstelle %q hat keine IP-Adresse", name)
	}
	return nil
}
