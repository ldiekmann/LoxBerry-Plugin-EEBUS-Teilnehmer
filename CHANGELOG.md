# Änderungen

## 0.1.15 Beta · 2026-12-22 (experimenteller Pre-release)

- Leistungsparameter direkt in der Oberfläche erläutert; keine automatische Änderung vorhandener Werte.
- Vier zusätzliche, nicht-retained MQTT-Topics: numerischer Betriebszustand (0–5) und Kommunikation pro Richtung. Bisherige Topics, Limitcodes und Protokollübergänge unverändert.
- JSON-Zustand vor Betriebsbereitschaft auf `NOT_READY` vereinheitlicht.
- Loxone-Auswertung für -2, -1, 0 und positive Wattwerte dokumentiert.
- Am 22.12.2026 bestanden die automatisierten Tests einschließlich Race-Detector, go vet, Linux-ARM64-Build, Modulprüfung, SHA-256-Prüfung sowie Quellcode- und Binärscan (keine bekannten Schwachstellen gefunden). Das lokale Upgrade bestätigte Versionsanzeige, erhaltene Einstellungen, aktiven SHIP-Dienst, 15 MQTT-Topics (vier bestehende Abonnements), Zustands-Code 0, Limit -2 und JSON-Zustand NOT_READY ohne gekoppelte Gegenstelle. Eine reale Steuerbox und aktive Anlagenregelung wurden nicht getestet.
- Betreiber meldete nach Konfiguration der Ersatzwerte erfolgreiche Verbindung/Erprobung von 0.1.14-beta mit dem Handwerkertool; kein Test mit realer FNN-Steuerbox.

## 0.1.14 Beta · 2026-12-19 (experimenteller Pre-release)

- Sicherheitsupdate von `golang.org/x/net` v0.63.0 auf v0.64.0 für [GO-2026-7051](https://pkg.go.dev/vuln/GO-2026-7051) und [GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052). Der Scan der Vorgängerversion 0.1.13-beta fand in der Binärdatei betroffene Symbole; die Quellcodeanalyse meldete keine erreichbaren Schwachstellen. Daraus folgt kein bestätigter Exploit.
- Neue Versionsnummer zur eindeutigen Unterscheidung vom lokal installierten Stand 0.1.13-beta. EEBUS- und MQTT-Funktionsumfang unverändert.
- Modulprüfung, vollständiger automatisierter Testsatz inkl. Netzwerktests und Race-Detector, go vet und Linux-ARM64-Build erfolgreich. Quellcode- und Binärscan mit govulncheck v1.10.0, Go 1.27.5, Schwachstellendatenbank vom 16.12.2026: jeweils keine bekannten Schwachstellen gefunden.
- Lizenzsammlung (33 Modulverzeichnisse, 17 im Binary ausgewiesene Module, 4 Go-Vendor-Module, 66 Originaldateien) erstellt; beide lokal gebauten ZIPs bestanden SHA-256- und Integritätsprüfung.
- Lokales Upgrade von 0.1.13-beta auf 0.1.14-beta auf Raspberry Pi 5 mit LoxBerry 4.0.0.15 erfolgreich: neue Version angezeigt, MQTT-Lebenszeichen empfangen und bisherige Einstellungen erhalten.
- Reale Steuerbox weiterhin nicht vorhanden oder getestet. Experimenteller Pre-release ausschließlich zur Erprobung ohne aktive Anlagenregelung; vollständige Abnahme, Freigabe für aktiven Betrieb, Nachweis der regulatorischen Eignung und MGCP stehen weiterhin aus.

## 0.1.13 Beta · 2026-12-19 (lokal installierte Testfassung)

- Migration der EEBUS-Abhängigkeiten auf evcc eebus-go 1.0.1, ship-go 1.0.0 und spine-go 1.0.1; Versionsanzeige im LoxBerry-Kopf.
- LPC/LPP-Zustandsautomaten in die Bridge integriert; getrennte Heartbeats, Protokoll-Limitdauer, Initialisierung/Failsafe und SPINE-Schreibbestätigung.
- Beide Ersatzwerte müssen ausdrücklich konfiguriert werden, keine implizite Null-Watt-Konfiguration. Gemeinsame Failsafe-Mindestdauer 2–24 Stunden.
- Neue Zustandsanzeigen in Adminpanel und MQTT; bisherige Zahlencodierung der Limits unverändert.
- Automatisierter Gesamttest mit Race-Detector, go vet und ARM64-Build des Integrationsstands bestanden. Lizenzsammlung aus dem tatsächlich gebauten Go-Modulgraphen; Paketbau prüft SHA256 des Binary und der Lizenzdateien. SHA-256-Prüfung beider Release-ZIP-Dateien und ZIP-Integritätsprüfung bestanden.
- Lokaler Installationstest am 19.12.2026 auf Raspberry Pi 5 mit LoxBerry 4.0.0.15 (ARM64): Version 0.1.13-beta wird im Plugin-Kopf angezeigt; vorhandene Konfiguration und MQTT-Zugang bleiben erhalten; Live-Status und MQTT-Publikationen funktionieren.
- Alle elf Bridge-Topics sind im MQTT Gateway V2 sichtbar. Ohne Steuerbox und mit nicht festgelegten Ersatzwerten: beide Betriebszustände `NOT_READY`, beide Limits `-2`, Ersatzwert- und Verbindungssignale `0`, MQTT-Verfügbarkeit `1`, wechselndes Lebenszeichen.
- Bekannte Unstimmigkeit: Im JSON-Status ist das Feld `betriebszustand` vor Betriebsbereitschaft leer, während die separaten Zustands-Topics `NOT_READY` liefern.
- Offen: Test mit realer Steuerbox (noch nicht durchgeführt), End-to-End-Abnahme einschließlich der Loxone-Grenzwertauswertung und Ausfalllogik, aktueller Sicherheitsscan des Release-Builds und Veröffentlichung. MGCP ist noch nicht implementiert. Die Beta ist nicht für einen unbeaufsichtigten aktiven Steuerbetrieb freigegeben.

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
