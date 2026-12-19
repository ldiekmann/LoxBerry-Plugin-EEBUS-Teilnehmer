# EEBUS-Teilnehmer für LoxBerry · 0.1.13 Beta

Das Plugin empfängt und quittiert LPC- und LPP-Vorgaben einer gekoppelten EEBUS-Gegenstelle über SHIP/SPINE. Es gibt deren Zustand per MQTT an ein externes Energiemanagementsystem (EMS) weiter, etwa an Loxone. Das EMS steuert die Anlage. Die SPINE-Quittierung bestätigt die Annahme der Vorgabe am Plugin. MQTT-PUBACK und EMS-Rückmeldungen sind getrennte Signale, aus denen sich keine physische Umsetzung ableiten lässt.

Diese Beta ist für Erprobung vorgesehen. Die Interoperabilität mit einer realen FNN-Steuerbox und die Konformität nach § 14a EnWG sind offen.

## Änderungen in 0.1.13-beta

Der Entwicklungsbranch verwendet den evcc-Stack, getrennte LPC-/LPP-Zustandsautomaten und einen festen EEBUS-Heartbeat-Timeout von 120 s. Der Integrationsstand hat die automatisierten Tests mit Race-Detector, go vet und ARM64-Build bestanden. Diese Fassung ist zur lokalen Erprobung ohne aktive Anlagenregelung bestimmt; Veröffentlichung und reale Interoperabilität sind noch ausstehend. Die neuen Zustände und das abweichende Verhalten bei Ausfällen sind in der [Installationsanleitung](Installation-Beta.md#änderungen-gegenüber-0112-beta) beschrieben.

## Einstieg

- Zielplattform ist LoxBerry 4 mit systemd unter Linux ARM64 (`aarch64`), beispielsweise auf Raspberry Pi 5. Verwende eine LoxBerry-Version mit korrigierter Architekturprüfung, mindestens 4.0.0.15.
- Verwende aus den lokal erzeugten Testdateien (oder nach Freigabe den Release-Dateien) das Archiv `EEBUS-Teilnehmer-LoxBerry4-0.1.13-beta-arm64.zip` für die manuelle Installation über die Plugin-Verwaltung.
- Die Adminseite aktualisiert Status, Messwerte, erkannte Geräte und Dienstprotokoll automatisch alle fünf Sekunden im sichtbaren Tab. Ungespeicherte Eingaben bleiben beim Abruf erhalten.
- Die [Installationsanleitung](Installation-Beta.md) enthält Upgrade, SKI-Kopplung, MQTT-Topics und Ausfalltests. Der [Wiki-Text](LoxWiki-Beta.txt) verwendet DokuWiki-Syntax.
- Das Quellarchiv enthält Go-Code, LoxBerry-Dateien und die Build-Anleitung. `source.tar.gz` im Installations-ZIP enthält denselben Quellstand.

## Entwicklung

Für diesen Release wurde Go **1.27.5** verwendet. Das Modul fordert mindestens Go 1.26.0. Für einen erneuten Release-Build verwende die dokumentierte Patchversion.

```sh
go mod download all
go mod verify
EEBUS_TEST_NETWORK=1 go test -count=1 -race ./...
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go vet ./...
mkdir -p dist/0.1.13-beta
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -mod=readonly -trimpath -buildvcs=false -ldflags '-s -w' -o dist/0.1.13-beta/eebus-bridge .
python3 scripts/refresh_licenses.py dist/0.1.13-beta/eebus-bridge
python3 scripts/package_release.py dist/0.1.13-beta/eebus-bridge dist/0.1.13-beta
```

Der Netzwerktestschalter aktiviert lokale Unix-Socket- und MQTT-Loopback-Tests. Die [Releaseanleitung](Beta-veroeffentlichen.md) dokumentiert Paketbau und Prüfung. In [SECURITY.md](SECURITY.md) steht der Meldeweg für Sicherheitsprobleme.

## Lizenz

Der eigene Plugin-Code steht unter der [MIT-Lizenz](LICENSE). Die [Third-Party Notices](THIRD-PARTY-NOTICES.md) dokumentieren die Fremdkomponenten und Lizenztexte.
