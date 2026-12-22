# EEBUS-Teilnehmer für LoxBerry · 0.1.15 Beta

Das Plugin empfängt und quittiert LPC- und LPP-Vorgaben einer gekoppelten EEBUS-Gegenstelle über SHIP/SPINE. Es gibt deren Zustand per MQTT an ein externes Energiemanagementsystem (EMS) weiter, etwa an Loxone. Das EMS steuert die Anlage. Die SPINE-Quittierung bestätigt die Annahme der Vorgabe am Plugin. MQTT-PUBACK und EMS-Rückmeldungen sind getrennte Signale, aus denen sich keine physische Umsetzung ableiten lässt.

**Experimenteller Pre-release – ausschließlich zur Erprobung ohne aktive Anlagenregelung.** Eine reale FNN-Steuerbox war nicht vorhanden und wurde nicht getestet. Die Interoperabilität und die Konformität nach § 14a EnWG sind nicht nachgewiesen. Vor dem aktiven Einsatz ist eine vollständige Abnahme einschließlich der konkreten EMS-Ausfalllogik und der Auswertung aller Limitcodes erforderlich.

## Änderungen in 0.1.15-beta

- Erläuterungen zu Nennleistungen, Ersatzwerten und Failsafe direkt in der Konfiguration.
- Numerische Betriebszustände und getrennte Kommunikationssignale für LPC und LPP zusätzlich zu den bisherigen MQTT-Ausgängen; bestehende Abonnements und Limitcodes bleiben unverändert.
- JSON-Zustand vor Betriebsbereitschaft ebenfalls `NOT_READY`.
- [Loxone-Auswertungslogik](Installation-Beta.md#hinweise-zur-späteren-integration-in-loxone) ergänzt. Keine automatische Änderung der Anlagenparameter oder der EEBUS-Protokollzustände.

Am 22.12.2026 bestanden die automatisierten Tests einschließlich Race-Detector, go vet, Linux-ARM64-Build, Modulprüfung, SHA-256-Prüfung sowie Quellcode- und Binärscan (keine bekannten Schwachstellen gefunden). Das lokale Upgrade bestätigte Versionsanzeige, erhaltene Einstellungen, aktiven SHIP-Dienst, 15 MQTT-Topics (vier bestehende Abonnements), Zustands-Code 0, Limit -2 und JSON-Zustand NOT_READY ohne gekoppelte Gegenstelle. Eine reale Steuerbox und aktive Anlagenregelung wurden nicht getestet.

## Änderungen in 0.1.14-beta

Sicherheitsupdate von `golang.org/x/net` auf v0.64.0 gegen die in der Binäranalyse von 0.1.13-beta gefundenen Schwachstellen [GO-2026-7051](https://pkg.go.dev/vuln/GO-2026-7051) und [GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052). Die erneute Quellcode- und Binäranalyse mit govulncheck v1.10.0 und Go 1.27.5 (Datenbankstand 16.12.2026) meldet keine bekannten Schwachstellen. Die lokal installierte Version bleibt eine Testfassung; ein Scan ist kein allgemeiner Sicherheitsnachweis. Die fachliche EEBUS- und MQTT-Logik bleibt unverändert.

## Änderungen seit 0.1.12-beta (in 0.1.13-beta eingeführt)

Der Entwicklungsbranch verwendet den evcc-Stack, getrennte LPC-/LPP-Zustandsautomaten und einen festen EEBUS-Heartbeat-Timeout von 120 s. Der Integrationsstand hat die automatisierten Tests mit Race-Detector, go vet und ARM64-Build bestanden. Die Fassung 0.1.14-beta ist als experimenteller Pre-release für weitere Tests ohne aktive EEBUS-Anlagenregelung vorgesehen. Die reale Interoperabilität ist noch nicht geprüft. Die neuen Zustände und das abweichende Verhalten bei Ausfällen sind in der [Installationsanleitung](Installation-Beta.md#änderungen-gegenüber-0112-beta) beschrieben.

## Erprobungsstand und offene Punkte

**Stand der dokumentierten Installations- und Sicherheitstests: 19.12.2026.** Die nachstehende Tabelle trennt den Installationstest der Vorgängerversion 0.1.13-beta von den bestätigten Prüfungen der aktualisierten Version 0.1.14-beta. Lokaler Installationstest auf Raspberry Pi 5, LoxBerry 4.0.0.15, Linux ARM64, mit MQTT Gateway V2. Keine reale Steuerbox vorhanden oder getestet.

| Prüfung | Ergebnis |
| --- | --- |
| Automatisierte Integrations- und Race-Tests, go vet, ARM64-Build | Bestanden für 0.1.13-beta und 0.1.14-beta |
| SHA-256 und ZIP-Integrität der lokal gebauten Archive | Für beide Versionen bestanden |
| Installation/Upgrade, Versionsanzeige, vorhandene Konfiguration, Live-Status | In 0.1.13-beta lokal geprüft |
| MQTT Gateway V2 | In 0.1.13-beta alle elf Topics sichtbar; Lebenszeichen wird aktualisiert |
| Zustand ohne Steuerbox und ohne festgelegte Ersatzwerte (0.1.13-beta) | Beide Zustands-Topics `NOT_READY`, beide Limits `-2`, keine EEBUS-Verbindung |
| Reale Steuerbox, End-to-End-Regelung von Loxone/Huawei und Netzbetreiber-Abnahme | Nicht getestet bzw. nicht nachgewiesen |
| Sicherheitsprüfung von 0.1.13-beta | Quellcodeanalyse: keine erreichbaren Schwachstellen; Binäranalyse: zwei Befunde in x/net |
| Sicherheitsprüfung 0.1.14-beta | Quellcode- und Binärscan: keine bekannten Schwachstellen gefunden |
| Upgrade auf 0.1.14-beta | Version angezeigt, Einstellungen erhalten, MQTT-Lebenszeichen empfangen |

### Geplante Arbeiten

- [ ] Reale Steuerbox koppeln; LPC und LPP einschließlich Heartbeat, Failsafe, Ablauf und Wiederverbindung nach der Installationsanleitung praktisch prüfen.
- [ ] In Loxone die numerischen Zustands-Topics `eebus/lpc_Betriebszustand_Code` und `eebus/lpp_Betriebszustand_Code` sowie bei Bedarf die beiden optionalen Text-Topics `eebus/lpc_Betriebszustand` und `eebus/lpp_Betriebszustand` für Visualisierung, Diagnose und ggf. Failsafe-Benachrichtigungen ergänzen, sobald eine Steuerbox vorhanden ist. Bis dahin sind die bestehenden Abonnements ausreichend für die bisherige Statusanzeige.
- [ ] Vor jeder aktiven EEBUS-Anlagenregelung die Loxone-Grenzwertauswertung prüfen: `-2` ist ungültig, `-1` bedeutet keine externe Begrenzung, `0` ist ein aktives Null-Watt-Limit und positive Werte sind Leistungsgrenzen. Diese Fälle dürfen nicht pauschal zusammengefasst werden. MQTT-Verfügbarkeit, Lebenszeichen, Gültigkeit und sichere Ausfalllogik separat berücksichtigen. Tatsächliche Umsetzung an der Anlage nachweisen.
- [x] JSON-Zustandsanzeige im Quellcode vereinheitlicht (0.1.15-beta).
- [ ] MGCP (Monitoring of Grid Connection Point) als zukünftigen EEBUS-Use-Case prüfen und implementieren; gehört noch nicht zum Funktionsumfang.
- [x] Sicherheitsprüfung des lokalen Builds 0.1.14-beta (19.12.2026) und 0.1.15-beta (22.12.2026).
- [ ] Weitere Erprobung, vollständige Abnahme und Freigabe vor aktivem Anlagenbetrieb bzw. vor einem stabilen Release. Der experimentelle Pre-release darf entsprechend der [Releaseanleitung](Beta-veroeffentlichen.md) bereits zur Erprobung verteilt werden.

Die bisherige lokale Erprobung ist kein Nachweis der Konformität nach § 14a EnWG oder der erfolgreichen Steuerung einer PV-/Speicheranlage durch eine reale Steuerbox.

## Einstieg

- Zielplattform ist LoxBerry 4 mit systemd unter Linux ARM64 (`aarch64`), beispielsweise auf Raspberry Pi 5. Verwende eine LoxBerry-Version mit korrigierter Architekturprüfung, mindestens 4.0.0.15.
- Verwende aus den lokal erzeugten Testdateien (oder nach Freigabe den Release-Dateien) das Archiv `EEBUS-Teilnehmer-LoxBerry4-0.1.15-beta-arm64.zip` für die manuelle Installation über die Plugin-Verwaltung.
- Die Adminseite aktualisiert Status, Messwerte, erkannte Geräte und Dienstprotokoll automatisch alle fünf Sekunden im sichtbaren Tab. Ungespeicherte Eingaben bleiben beim Abruf erhalten.
- Die [Installationsanleitung](Installation-Beta.md) enthält Upgrade, SKI-Kopplung, MQTT-Topics und Ausfalltests. Der [Wiki-Text](LoxWiki-Beta.txt) verwendet DokuWiki-Syntax.
- Das Quellarchiv enthält Go-Code, LoxBerry-Dateien und die Build-Anleitung. `source.tar.gz` im Installations-ZIP enthält denselben Quellstand.

## Entwicklung

Für den geprüften Build wurde Go **1.27.5** verwendet. Das Modul fordert mindestens Go 1.26.0. Für einen erneuten Release-Build verwende die dokumentierte Patchversion.

```sh
go mod download all
go mod verify
EEBUS_TEST_NETWORK=1 go test -count=1 -race ./...
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go vet ./...
mkdir -p dist/0.1.15-beta
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -mod=readonly -trimpath -buildvcs=false -ldflags '-s -w' -o dist/0.1.15-beta/eebus-bridge .
python3 scripts/refresh_licenses.py dist/0.1.15-beta/eebus-bridge
python3 scripts/package_release.py dist/0.1.15-beta/eebus-bridge dist/0.1.15-beta
```

Der Netzwerktestschalter aktiviert lokale Unix-Socket- und MQTT-Loopback-Tests. Die [Releaseanleitung](Beta-veroeffentlichen.md) dokumentiert Paketbau und Prüfung. In [SECURITY.md](SECURITY.md) steht der Meldeweg für Sicherheitsprobleme.

## Lizenz

Der eigene Plugin-Code steht unter der [MIT-Lizenz](LICENSE). Die [Third-Party Notices](THIRD-PARTY-NOTICES.md) dokumentieren die Fremdkomponenten und Lizenztexte.
