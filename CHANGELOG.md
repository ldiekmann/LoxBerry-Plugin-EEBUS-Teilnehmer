# Änderungen

## 0.1.13 Beta · 2026-12-19 (lokale Testfassung)

- Migration der EEBUS-Abhängigkeiten auf evcc eebus-go 1.0.1, ship-go 1.0.0 und spine-go 1.0.1; Versionsanzeige im LoxBerry-Kopf.
- LPC/LPP-Zustandsautomaten in die Bridge integriert; getrennte Heartbeats, Protokoll-Limitdauer, Initialisierung/Failsafe und SPINE-Schreibbestätigung.
- Beide Ersatzwerte müssen ausdrücklich konfiguriert werden, keine implizite Null-Watt-Konfiguration. Gemeinsame Failsafe-Mindestdauer 2–24 Stunden.
- Neue Zustandsanzeigen in Adminpanel und MQTT; bisherige Zahlencodierung der Limits unverändert.
- Automatisierter Gesamttest mit Race-Detector, go vet und ARM64-Build des Integrationsstands bestanden. Lizenzsammlung aus dem tatsächlich gebauten Go-Modulgraphen; Paketbau prüft SHA256 des Binary und der Lizenzdateien. Praxistest und Veröffentlichung stehen noch aus.

## 0.1.12 Beta · 2026-12-07

- Die Adminseite ruft Live-Status, Messwerte, Geräteliste und Protokollvorschau alle fünf Sekunden per AJAX ab. Der manuelle Abruf bleibt verfügbar. Ungespeicherte Eingaben bleiben erhalten. Die Seite zeigt den letzten erfolgreichen Abruf und Kommunikationsfehler. Hintergrund-Tabs pausieren, automatische und manuelle Abrufe überschneiden sich nicht.

- SHIP wiederholt fehlgeschlagene Startversuche im Fünf-Sekunden-Takt. Wiederholte gleichlautende Fehler fluten das Dienstprotokoll nicht.
- Paho MQTT auf 1.5.2 aktualisiert und eingehende MQTT-Pakete auf 16 KiB Nutzlänge des MQTT-Frames begrenzt. EMS-Werte außerhalb von ±10.000.000 W werden verworfen. Laufende Publish-Wartezeiten reagieren auf Dienststopp.
- Gorilla WebSocket auf die Fix-Version für GO-2026-6278 gesetzt. `golang.org/x/net` auf v0.63.0 und `miekg/dns` auf v1.1.74 aktualisiert. Der aufgelöste Stack verwendet außerdem `x/sys` v0.50.0 und `x/sync` v0.23.0.
- Das CSV-Regelprotokoll rotiert bei 8 MiB. In der Adminoberfläche sind die aktuelle und vorherige Datei einzeln abrufbar. Die Upgrade-Sicherung umfasst beide und bleibt bis zum Start des neuen Dienstes erhalten.
- Linux ARM64 in den Plugin-Metadaten angegeben und Rechtewechsel im Installationsskript korrigiert.
- MIT-Lizenz, Fremdlizenzübersicht, Sicherheits-Hinweise und Releaseanleitung ergänzt. Bestehende MQTT-Topic-Namen und die LoxBerry-Plugin-ID bleiben erhalten.

## 0.1.11 · Ausgangsversion

- EEBUS-SHIP/SPINE mit manueller SKI-Kopplung und Weitergabe von LPC/LPP an MQTT.
- EMS-Rückmeldungen, CSV-Regelprotokoll und LoxBerry-Adminoberfläche.
