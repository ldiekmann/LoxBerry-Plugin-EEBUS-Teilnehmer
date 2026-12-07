# EEBUS-Teilnehmer 0.1.12 Beta zur Veröffentlichung vorbereiten

## Lokal prüfen und bauen

Voraussetzungen sind Go 1.27.4, Python 3, ZIP-Prüfwerkzeuge und `govulncheck` v1.10.0. Beziehe Go über die [offizielle Downloadseite](https://go.dev/dl/) und prüfe die passende SHA-256-Summe. Verwende für den Release dieselbe Go-Patchversion wie für den Scan.

```sh
export GOTOOLCHAIN=local
go version
go mod download
go mod verify
EEBUS_TEST_NETWORK=1 go test -count=1 -race -cover ./...
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go vet ./...
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 govulncheck -show verbose ./...

mkdir -p dist
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -mod=readonly -trimpath -buildvcs=false -ldflags '-s -w' -o dist/eebus-bridge .
go version -m dist/eebus-bridge
govulncheck -mode binary -show verbose dist/eebus-bridge
python3 scripts/package_release.py dist/eebus-bridge dist
(cd dist && shasum -a 256 -c SHA256SUMS)
unzip -t dist/EEBUS-Teilnehmer-LoxBerry4-0.1.12-beta-arm64.zip
unzip -t dist/EEBUS-Teilnehmer-0.1.12-beta-Quellcode.zip
```

Race-Tests benötigen die native C-Toolchain und lokale Test-Sockets. Der Linux-ARM64-Build ist statisch und benötigt keine C-Toolchain. Bei Versionsänderungen den Versionsstring in `config.go`, die numerische Version in `plugin/plugin.cfg` und die Dokumentation aktualisieren. Lizenztexte und `THIRD-PARTY-NOTICES.md` nach Änderungen am Abhängigkeitsgraphen neu abgleichen. Der Paketbau kopiert die mitgelieferten und geprüften Lizenztexte.

## Zielsystem abnehmen

1. Neuinstallation auf Linux ARM64 mit LoxBerry und systemd durchspielen. Adminseite, Live-Aktualisierung, Neustart nach Konfigurationsänderung, Kopplung, MQTT und CSV-Downloads prüfen.
2. Upgrade von 0.1.11 mit vorhandener Identität und Einstellungen erproben. SKI, Konfiguration, Dienststatus und CSV-Dateien vor und nach dem Upgrade vergleichen. Danach Deinstallation prüfen.
3. Mit einer realen Gegenstelle die Ausfalltests aus [Installation-Beta.md](Installation-Beta.md) durchführen. Befunde und genaue Testumgebung im Release dokumentieren.

## Dateien für den Pre-release

- `EEBUS-Teilnehmer-LoxBerry4-0.1.12-beta-arm64.zip` ist das Installations-Asset.
- `EEBUS-Teilnehmer-0.1.12-beta-Quellcode.zip` ist das vollständige Quell-Asset und die Grundlage für den Repository-Import.
- `SHA256SUMS` gehört direkt zu diesen beiden unveränderten ZIPs. GitHubs automatisch erzeugte Quellarchive haben andere Prüfsummen.
- `LoxWiki-Beta.txt` ist der DokuWiki-Quelltext. Ergänze im Wiki den veröffentlichten Download- und Projektlink, sobald die echten URLs feststehen. Nutze das Icon aus `plugin/icons/icon_512.png`.

Optionalen Veröffentlichungsschritt nach der Abnahme durchführen. Im Projekt die private Schwachstellenmeldung aktivieren. Den exakten Quellstand unter `v0.1.12-beta` taggen und den GitHub-Release als Pre-release markieren. Die zwei ZIPs und `SHA256SUMS` hochladen, Downloads erneut prüfen und die Beta mit ihren Testgrenzen beschreiben. Die LoxBerry-Metadaten verwenden `0.1.12` für die Versionsprüfung. Die bestehende Autorzeile ist Teil der Upgrade-Identität. Die Beta wird manuell installiert, automatische Updates sind deaktiviert.

Dieser Paketstand enthält die Live-Aktualisierung. Falls die frühere lokale 0.1.12-Beta bereits bereitliegt, beide ZIPs zusammen mit der neuen `SHA256SUMS` ersetzen.

Als Einstieg für die Wiki-/Kataloganlage dient die [Entwicklerdokumentation von LoxBerry](https://wiki.loxberry.de/entwickler/plugin_fur_den_loxberry_entwickeln_ab_version_1x/start). Für den Release liegt kein Nachweis der Konformität nach § 14a EnWG vor.
