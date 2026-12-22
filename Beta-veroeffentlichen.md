# EEBUS-Teilnehmer 0.1.15 Beta zur Veröffentlichung vorbereiten

## Lokal prüfen und bauen

Am 22.12.2026 bestanden die automatisierten Tests einschließlich Race-Detector, go vet, Linux-ARM64-Build, Modulprüfung, SHA-256-Prüfung sowie Quellcode- und Binärscan (keine bekannten Schwachstellen gefunden). Das lokale Upgrade bestätigte Versionsanzeige, erhaltene Einstellungen, aktiven SHIP-Dienst, 15 MQTT-Topics (vier bestehende Abonnements), Zustands-Code 0, Limit -2 und JSON-Zustand NOT_READY ohne gekoppelte Gegenstelle. Eine reale Steuerbox und aktive Anlagenregelung wurden nicht getestet.

Voraussetzungen sind Go 1.27.5, Python 3, ZIP-Prüfwerkzeuge und `govulncheck` v1.10.0. Beziehe Go über die [offizielle Downloadseite](https://go.dev/dl/) und prüfe die passende SHA-256-Summe. Verwende für den Release dieselbe Go-Patchversion wie für den Scan.

```sh
export GOTOOLCHAIN=local
go version
go mod download all
go mod verify
EEBUS_TEST_NETWORK=1 go test -count=1 -race -cover ./...
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go vet ./...
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 govulncheck -show verbose ./...

mkdir -p dist/0.1.15-beta
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -mod=readonly -trimpath -buildvcs=false -ldflags '-s -w' -o dist/0.1.15-beta/eebus-bridge .
go version -m dist/0.1.15-beta/eebus-bridge
govulncheck -mode binary -show verbose dist/0.1.15-beta/eebus-bridge
python3 scripts/refresh_licenses.py dist/0.1.15-beta/eebus-bridge
python3 scripts/package_release.py dist/0.1.15-beta/eebus-bridge dist/0.1.15-beta
(cd dist/0.1.15-beta && shasum -a 256 -c SHA256SUMS)
unzip -t dist/0.1.15-beta/EEBUS-Teilnehmer-LoxBerry4-0.1.15-beta-arm64.zip
unzip -t dist/0.1.15-beta/EEBUS-Teilnehmer-0.1.15-beta-Quellcode.zip
```

Race-Tests benötigen die native C-Toolchain und lokale Test-Sockets. Der Linux-ARM64-Build ist statisch und benötigt keine C-Toolchain. Bei Versionsänderungen den Versionsstring in `config.go`, die numerische Version in `plugin/plugin.cfg` und die Dokumentation aktualisieren. Die Lizenzsammlung wird mit `scripts/refresh_licenses.py` aus Originalmodulen und der Go-Distribution erzeugt. Das Paket-Skript überprüft die Hashes des gebauten Binary, der Third-Party Notices und der Lizenzdateien. Vor öffentlicher Verteilung die Originaltexte und weitere Pflichten prüfen.

## Zielsystem abnehmen

1. Neuinstallation auf Linux ARM64 mit LoxBerry und systemd durchspielen. Adminseite, Live-Aktualisierung, Neustart nach Konfigurationsänderung, Kopplung, MQTT und CSV-Downloads prüfen.
2. Upgrade von 0.1.11 mit vorhandener Identität und Einstellungen erproben. SKI, Konfiguration, Dienststatus und CSV-Dateien vor und nach dem Upgrade vergleichen. Danach Deinstallation prüfen.
3. Mit einer realen Gegenstelle die Ausfalltests aus [Installation-Beta.md](Installation-Beta.md) durchführen. Befunde und genaue Testumgebung im Release dokumentieren.

**Erprobungsstand 19.12.2026:** Die lokale Installation der Vorgängerversion 0.1.13-beta auf Raspberry Pi 5 mit LoxBerry 4.0.0.15, Versionsanzeige, Übernahme der vorhandenen Konfiguration, MQTT-Verfügbarkeit, Lebenszeichen und alle elf Topics sind geprüft; SHA-256 und ZIP-Integrität der lokal gebauten Archive ebenfalls. Die vollständige Zielsystem-Abnahme (einschließlich der Ausfall-, Kopplungs- und Deinstallationstests) ist damit nicht erledigt. Eine reale Steuerbox war nicht vorhanden und wurde nicht getestet. Der Binärscan von 0.1.13-beta fand GO-2026-7051 und GO-2026-7052 in x/net. Für 0.1.14-beta wurde x/net auf v0.64.0 aktualisiert. Die Tests inklusive Race-Detector, go vet, ARM64-Build, Quellcode- und Binärscan sowie ZIP- und SHA-256-Prüfung der 0.1.14-beta wurden erfolgreich durchgeführt. Beide Scans mit govulncheck v1.10.0 (Go 1.27.5, Datenbankstand 16.12.2026) meldeten keine bekannten Schwachstellen. Das lokale Upgrade bestätigte Versionsanzeige, Übernahme der Einstellungen und MQTT-Lebenszeichen. Die vollständige Abnahme steht weiterhin aus. Siehe [Erprobungsstand im README](README.md#erprobungsstand-und-offene-punkte).

Nach Änderungen an der Dokumentation die beiden Release-Archive und SHA256SUMS mit dem Paket-Skript erneut erzeugen und prüfen, damit die enthaltenen Quellen und Beschreibungen dem zu taggenden Stand entsprechen.

## Dateien für den Pre-release

- `EEBUS-Teilnehmer-LoxBerry4-0.1.15-beta-arm64.zip` ist das Installations-Asset.
- `EEBUS-Teilnehmer-0.1.15-beta-Quellcode.zip` ist das vollständige Quell-Asset und die Grundlage für den Repository-Import.
- `SHA256SUMS` gehört direkt zu diesen beiden unveränderten ZIPs. GitHubs automatisch erzeugte Quellarchive haben andere Prüfsummen.
- `LoxWiki-Beta.txt` ist der DokuWiki-Quelltext. Ergänze im Wiki den veröffentlichten Download- und Projektlink, sobald die echten URLs feststehen. Nutze das Icon aus `plugin/icons/icon_512.png`.

Der experimentelle Pre-release kann nach den dokumentierten Software-, Sicherheits-, Paket- und lokalen Installationstests zur weiteren Erprobung bereitgestellt werden. Die vollständige Zielsystem- und Anlagenabnahme bleibt Voraussetzung für eine Freigabe zum aktiven Anlagenbetrieb oder einen stabilen Release. Im Projekt die private Schwachstellenmeldung aktivieren. Den exakten Quellstand unter `v0.1.15-beta` taggen und den GitHub-Release als Pre-release markieren. Die zwei ZIPs und `SHA256SUMS` hochladen, Downloads erneut prüfen und die Beta mit ihren Testgrenzen beschreiben. Die LoxBerry-Metadaten verwenden `0.1.15` für die Versionsprüfung. Die bestehende Autorzeile ist Teil der Upgrade-Identität. Die Beta wird manuell installiert, automatische Updates sind deaktiviert.

Die 0.1.15-beta dient ausschließlich Tests ohne aktive Anlagenregelung. Vorgängerversion und Konfiguration getrennt sichern. **Keine Freigabe zum aktiven Betrieb.** Eine reale Steuerbox wurde noch nicht getestet. Der Release-Text muss diese Einschränkung unmittelbar sichtbar machen und auf die Voraussetzungen in der Installationsanleitung ausdrücklich hinweisen. Vor einem aktiven Einsatz sind Kopplung, LPC/LPP, Heartbeat-/Failsafe-Verhalten, die getrennte Auswertung von -2, -1, 0 und positiven Limitwerten im EMS, MQTT-Ausfalllogik und tatsächliche Anlagenreaktion praktisch nachzuweisen. Rückmeldungen von Testern sind erwünscht.

Als Einstieg für die Wiki-/Kataloganlage dient die [Entwicklerdokumentation von LoxBerry](https://wiki.loxberry.de/entwickler/plugin_fur_den_loxberry_entwickeln_ab_version_1x/start). Für den Release liegt kein Nachweis der Konformität nach § 14a EnWG vor.
