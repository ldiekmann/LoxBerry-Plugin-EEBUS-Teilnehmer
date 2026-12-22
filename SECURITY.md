# Sicherheit

## Version und Meldeweg

Die aktuell lokal installierte Testversion ist 0.1.15 Beta. Die Vorgängerversion 0.1.14 Beta hob x/net auf v0.64.0 an (GO-2026-7051, GO-2026-7052). Quellcode- und Binärscan mit govulncheck v1.10.0 (Go 1.27.5, Datenbankstand 16.12.2026) meldeten am 19.12.2026 keine bekannten Schwachstellen. Der erneute Quellcode- und Binärscan für 0.1.15-beta am 22.12.2026 meldete ebenfalls keine bekannten Schwachstellen. Dies ersetzt weder laufende Sicherheitsaktualisierungen noch eine vollständige Sicherheits- und Anlagenabnahme. Nach Freischaltung von **Private vulnerability reporting** im GitHub-Projekt kannst du unter **Security → Advisories → Report a vulnerability** einen privaten Bericht einreichen. Die Adresse `example.invalid` in den historischen Plugin-Metadaten dient der Upgrade-Identität.

Bitte gib Plugin- und LoxBerry-Version, Architektur, den betroffenen Bereich und erwartetes sowie beobachtetes Verhalten an. Entferne Schlüssel, Passwörter, öffentliche IP-Adressen und produktive SKIs aus Anhängen.

## Vertrauensgrenzen

- SHIP lauscht auf dem eingestellten TCP-Port systemweit. Erlaube IPv4- und IPv6-Zugriff über die Host- oder VLAN-Firewall nur aus dem vorgesehenen EEBUS-Netz. Die Auswahl der Schnittstelle im Plugin begrenzt die mDNS-Erkennung.
- Verwende im Broker getrennte Konten und ACLs für Bridge und EMS. Bevorzuge `ssl://` mit einem vom LoxBerry vertrauten Zertifikat und passendem Hostnamen. `tcp://` überträgt MQTT-Daten und Zugangsdaten unverschlüsselt.
- Beschränke Zugriff auf LoxBerry-Administration, MQTT-Verkehr, lokale Plugin-Konfiguration und Sicherungen auf die vorgesehenen Benutzer. `identity.pem` enthält den privaten Schlüssel, `bridge.json` kann das MQTT-Passwort enthalten.
- EMS-Eingaben und Protokolleinträge belegen keine Anlagenreaktion. Die EMS-Steuerung muss Kommunikationsverlust und veraltete Daten selbst erkennen. Die Beta enthält keine bestätigte §-14a-Konformität.
