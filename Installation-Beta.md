# EEBUS-Teilnehmer 0.1.15 Beta installieren

## Zielsystem und Dateien

LoxBerry 4 mit systemd unter Linux ARM64 (`uname -m` liefert `aarch64`). Verwende mindestens LoxBerry 4.0.0.15 für die korrigierte Architekturprüfung. Das Installationsarchiv enthält die ausführbare Datei. Auf dem Zielsystem ist Go nicht erforderlich.

Lege das Installationsarchiv und `SHA256SUMS` in dasselbe Verzeichnis und prüfe das Archiv vor dem Upload in LoxBerry. Linux:

```sh
grep '  EEBUS-Teilnehmer-LoxBerry4-0.1.15-beta-arm64.zip$' SHA256SUMS | sha256sum -c -
```

Auf macOS ersetze `sha256sum -c -` durch `shasum -a 256 -c -`. Bei einem Upgrade von einer früheren Beta zuerst das Installations-ZIP der Vorgängerversion und den vorhandenen Plugin-Ordner unter `/opt/loxberry/config/plugins/eebusbridge/` sicher ablegen. Falls LoxBerry einen anderen Ordnernamen vergeben hat, verwende diesen. Die Sicherung enthält private Daten. Sichere besonders ältere CSV-Dateien vor dem Upgrade, wenn du den gesamten Verlauf langfristig aufbewahren willst.

## Installation und erste Verbindung

1. Öffne in der LoxBerry-Administration die Plugin-Verwaltung und lade das Installations-ZIP hoch. Prüfe anschließend das Installationsprotokoll.
2. Öffne **EEBUS-Teilnehmer**. Prüfe, ob die Adminoberfläche erreichbar ist. Der Dienst erzeugt lokal eine SHIP-Identität. Mit `systemctl status loxberry-eebus-bridge.service` und `journalctl -u loxberry-eebus-bridge.service -n 100 --no-pager` lässt sich der Dienst prüfen.
3. Wähle die Schnittstelle zum EEBUS-Netz und den SHIP-Port (Standard TCP 4712). Lege beide Ersatzwerte projektspezifisch fest; -1 blockiert den SHIP-Start. Speichere und warte auf den automatischen Neustart. Für die Erkennung muss `_ship._tcp.local` per mDNS (UDP 5353) verfügbar sein. Prüfe bei VLAN-Trennung zusätzlich die gezielte, bidirektionale TCP-Erreichbarkeit nach Maßgabe der beteiligten Geräte. Begrenze den Zugriff auf den Listener per Firewall.
4. Gleiche die 40-stellige SKI der Gegenstelle mit einem verlässlichen Wert am Gerät oder in dessen Verwaltung ab. Gib die Gegenstelle im Plugin frei und nutze, soweit das Gerät dies erfordert, die lokale SKI für die Kopplung am Gerät. Prüfe getrennt `SHIP verbunden` und den EEBUS-Heartbeat.
5. Trage Broker-URI und expliziten Port ein, beispielsweise `ssl://mqtt.example.org:8883`. Installiere eine interne CA bei Bedarf in den System-Truststore des LoxBerry. Nutze ein dediziertes Broker-Konto und verifiziere die ACLs, bevor du die Daten in die EMS-Steuerung übernimmst.

## Live-Aktualisierung der Adminseite

Im sichtbaren Browser-Tab ruft das Adminpanel alle fünf Sekunden per AJAX den EEBUS- und MQTT-Status, LPC/LPP, EMS-Messwerte, die Geräteliste und die Protokollanzeige ab. **Status aktualisieren** startet denselben Abruf sofort. Beide Wege verwenden höchstens eine laufende Statusabfrage. Im Hintergrund pausiert der Abruf. Beim Zurückkehren in den Tab wird wieder abgefragt.

Die Aktualisierung tauscht gezielt die Live-Anzeigen aus. Eingaben in den Einstellungen und im SKI-Feld bleiben erhalten. **Letzte erfolgreiche Aktualisierung** zeigt den Zeitpunkt des zuletzt geladenen Status. Die Zeitstempel an den EMS-Messwerten zeigen weiterhin deren tatsächlichen letzten Empfang. Bei einem Kommunikationsfehler erscheint eine Meldung und der zuletzt geladene Stand bleibt sichtbar. Ein erfolgreicher Folgeabruf entfernt die Meldung. Das Speichern der Konfiguration und die Kopplung lösen weiterhin den gewohnten Dienstneustart aus.

## Änderungen gegenüber 0.1.12-beta

**Nur für Tests ohne aktive Anlagenregelung.** Die folgenden Änderungen wurden in 0.1.13-beta eingeführt und gelten auch für 0.1.14-beta. Zusätzlich enthält 0.1.14-beta das Sicherheitsupdate von `golang.org/x/net` auf v0.64.0.

- LPC und LPP haben getrennte Zustände: `INIT`, `LIMITED`, `UNLIMITED_CONTROLLED`, `FAILSAFE`, `UNLIMITED_AUTONOMOUS`. Ohne SHIP-Start oder Gegenstelle ist der Zustand nicht bereit.
- Die beiden Ersatzwerte müssen bewusst für die Anlage festgelegt werden. Der bisherige Konfigurationswert `-1` bleibt beim Upgrade unverändert, blockiert aber den SHIP-Dienst, bis beide Werte angegeben sind. Es gibt keine automatische Umwandlung in 0 W.
- Der feste Heartbeat-Timeout beträgt 120 s; die Wiederaufnahme in INIT/FAILSAFE/AUTONOMOUS verlangt Heartbeat und anschließende Vorgabe innerhalb 60 s. Eine SHIP-Trennung macht das Kommunikationssignal sofort ungültig, setzt aber die Protokollfrist nicht vorzeitig zurück. Erneute Schreibzugriffe erfordern einen frischen Heartbeat.
- Die bisherige lokale maximale Limitgültigkeit entfällt. Eine Vorgabe ohne Dauer läuft nicht durch ein lokales Zeitlimit ab. Bei vorgegebener Dauer und gültigem Heartbeat wird nach Ablauf keine externe EEBUS-Begrenzung mehr wirksam. Die SPINE-Deaktivierung muss vor Ausgabe einer Freigabe bestätigt sein.
- INIT und FAILSAFE verwenden den konfigurierten Ersatzwert. Die Failsafe-Mindestdauer ist gemeinsam für beide Richtungen mit 2 bis 24 h einstellbar (bei älteren Konfigurationen: 2 h). Die vorgesehenen optionalen autonomen Übergänge nach 120 s in INIT bzw. nach Mindestdauer im FAILSAFE sind Entwicklungsentscheidungen. Diese dürfen nur nach Prüfung der konkreten Anlagen- und Netzbetreiberanforderungen als Anlagenfreigabe ausgewertet werden.
- Ein Heartbeat allein hebt FAILSAFE vor Ende der Mindestdauer nicht auf. Eine nicht bestätigte SPINE-Schreiboperation ergibt `-2` bis zu einer erneut bestätigten Anweisung. Die interne Callback-Frist von fünf Sekunden dient der Erkennung fehlender Bibliotheksbestätigungen, nicht der Protokoll-Zeitsteuerung.
- Die MQTT-Zahlenwerte bleiben `-2` (ungültig), `-1` (keine externe EEBUS-Begrenzung), `0` (aktives Null-Watt-Limit) und positive Wattwerte. `-1` ist **keine** Aufhebung vertraglicher oder lokaler Leistungsgrenzen. Die EMS-Ausfalllogik muss separat geprüft werden.
- Neue nicht-retained Topic-Suffixe: `lpc_Betriebszustand` und `lpp_Betriebszustand` (Text, zusätzlich `NOT_READY` vor Betriebsbereitschaft). Bei expliziten MQTT-ACLs beide Ausgänge erlauben. Im JSON-Status stehen je Richtung auch `betriebszustand`, `zustand_seit`, `heartbeat_am`, `kommunikation_ok` und `spine_sync_ausstehend`.
- Die SPINE-Quittierung/Eingangsbestätigung, MQTT-Übertragung und tatsächliche Umsetzung durch Loxone bzw. Huawei bleiben getrennte Ebenen. MGCP, Rückmeldung des tatsächlich eingehaltenen Netzanschlusspunkt-Limits, vollständige EEBUS-Interoperabilität und regulatorische Eignung sind noch zu prüfen.

## Einstellungen für Leistungsgrenzen

| Feld | Funktion |
| --- | --- |
| Nennleistung Bezug / Einspeisung | An die Gegenstelle gemeldete maximale Leistung des steuerbaren Systems in der jeweiligen Richtung. Keine automatische Begrenzung der Anlage durch das Plugin. |
| Ersatzwert Bezug / Einspeisung | In INIT und FAILSAFE ausgegebener Grenzwert. Muss zwischen 0 W und der jeweiligen Nennleistung liegen. -1 bedeutet nicht festgelegt. |
| Failsafe-Mindestdauer | 2–24 Stunden bis zum autonomen Zustand ohne erfolgreiche Wiederaufnahme. Eine protokollgemäße Wiederaufnahme kann vorher erfolgen. |
| Heartbeat-Timeout | Fest 120 Sekunden; getrennte Überwachung für LPC und LPP. |

Die Nennleistung ist kein Ersatz für die technischen und vertraglichen Anlagenlimits. Ersatzwerte gleich der Nennleistung bewirken gegenüber der Nennleistung keine zusätzliche Begrenzung. Konfigurationswerte nicht ohne Prüfung der konkreten Anlage und Netzbetreiberanforderungen übernehmen.

## MQTT-Vertrag

Die Bridge veröffentlicht mit QoS 1 unter dem konfigurierten Präfix (Standard `eebus`).

| Suffix | Bedeutung |
| --- | --- |
| `lpc_Bezugslimit`, `lpp_Einspeiselimit` | Ganzzahl in W. `≥ 0` aktives Limit einschließlich 0 W, `-1` keine externe EEBUS-Begrenzung, `-2` ungültige Vorgabe. Ein Bruchteil wird auf ganze Watt abgerundet. LPP wird als positiver Betrag übertragen. |
| `lpc_ErsatzwertAktiv`, `lpp_ErsatzwertAktiv` | `1` wenn der jeweilige lokale Ersatzwert aktiv ist, sonst `0`. |
| `lpc_Betriebszustand`, `lpp_Betriebszustand` | Text: INIT, LIMITED, UNLIMITED_CONTROLLED, FAILSAFE, UNLIMITED_AUTONOMOUS oder NOT_READY. |
| `lpc_Betriebszustand_Code`, `lpp_Betriebszustand_Code` | Numerischer lokaler Zustand: 0 NOT_READY, 1 INIT, 2 LIMITED, 3 UNLIMITED_CONTROLLED, 4 FAILSAFE, 5 UNLIMITED_AUTONOMOUS. Keine SPINE-Protokollcodes. |
| `lpc_Kommunikation_OK`, `lpp_Kommunikation_OK` | 1 bei bestätigter Kommunikation in der jeweiligen Richtung, sonst 0. Gültigkeit und Ausfallzustand separat auswerten. |
| `ship_Verbunden`, `eebus_Kommunikation_OK` | Jeweils `1` oder `0` für SHIP-Verbindung und EEBUS-Kommunikationszustand. Für eine verwertbare Vorgabe auch Limit und Ersatzwertstatus prüfen. |
| `status` | Zusammenhängender JSON-Schnappschuss mit Zeitstempel, Gültigkeit, Zustand, Rohwert und gegebenenfalls Ablaufzeit. |
| `mqtt_Verfuegbar` | Retained. `1` im Betrieb, `0` beim regulären Stopp oder über den Broker-Last-Will bei Verbindungsverlust. |
| `lebenszeichen` | Wechselnder Zahlenwert nach einem vom Broker bestätigten Publish-Durchlauf. Im Normalbetrieb ungefähr alle fünf Sekunden. |

Alle übrigen Ausgänge sind ohne Retain. Nutze `status`, falls das EMS zusammengehörige Werte als einen Datensatz braucht. Ein per Einzel-Topic empfangenes Limit kann vor seinen Statussignalen eintreffen. Das EMS muss beim Start und bei Watchdog-Timeout seinen projektspezifischen sicheren Zustand selbst wählen. Berücksichtige dabei den MQTT-Status, das ausbleibende Lebenszeichen, die EEBUS-Gültigkeit sowie die lokal konfigurierten Ersatzwerte. Ein Ersatzwert von `-1` in der **Plugin-Konfiguration** bedeutet nicht festgelegt. Solange einer der beiden Ersatzwerte nicht festgelegt ist, startet SHIP nicht; die Limit-Ausgaben bleiben ungültig.

Die Bridge liest unter `loxone/eebus/ems/` ausschließlich diese Rückmeldungen:

- `lpc_Bezugslimit_Sollwert`, `lpc_Bezugslimit_Rueckmeldung`
- `lpp_Einspeiselimit_Sollwert`, `lpp_Einspeiselimit_Rueckmeldung`
- `Netzleistung_Ist`, `Leistung_Ist`

Erwartet werden Dezimalzahlen in W mit Dezimalpunkt im Bereich ±10.000.000 W und ohne Retain. Die Werte dienen Anzeige und Protokollierung. Sie verändern keine empfangene EEBUS-Vorgabe. Pro Broker eine Instanz mit diesen Rückmelde-Topics betreiben oder die Installationen durch getrennte Broker isolieren.

Für den Handwerkertool-Test sind diese Rückmeldungen optional. `Netzleistung_Ist` ist für die am Netzanschlusspunkt gemessene Leistung vorgesehen. `Leistung_Ist` ist für einen separat im EMS erfassten Istwert vorgesehen, dessen Messpunkt du in Loxone festlegst. Wenn du dafür keinen eigenen Messwert hast, lass `loxone/eebus/ems/Leistung_Ist` weg. Die Anzeige bleibt ohne Empfang und der CSV-Eintrag meldet bei der vorgesehenen Stichprobe einen fehlenden Messwert.

| Broker-Konto | Lesen | Schreiben |
| --- | --- | --- |
| Bridge | Die sechs genannten EMS-Topics | Die 15 angegebenen Topic-Suffixe unter dem eigenen Präfix |
| EMS | Die 15 Bridge-Ausgänge | Die sechs genannten EMS-Topics |
| Andere Konten | Nur bei Bedarf | Keine Schreibrechte auf diese Topics |

## Hinweise zur späteren Integration in Loxone

Ab 0.1.15-beta können die beiden numerischen Zustands-Topics als analoge virtuelle Eingänge (Werte 0–5) und die richtungsbezogenen Kommunikationssignale als digitale Eingänge in Loxone verwendet werden. Die Text-Topics und alle bisherigen Ausgänge bleiben erhalten. Bei expliziten MQTT-ACLs die vier zusätzlichen Ausgänge freigeben. Die Zustandsnummer 0 bedeutet nicht bereit und darf nicht als Freigabe interpretiert werden.

Für **jede Richtung separat** gilt folgende Auswertung; bei Start, MQTT-Ausfall oder fehlendem frischem Lebenszeichen hat die projektspezifisch geprüfte lokale Ausfalllogik Vorrang:

| MQTT-Limit | Verhalten im EMS |
| --- | --- |
| -2 (oder anderer unerwarteter negativer Wert) | Ungültig; lokale Ausfalllogik verwenden. Nicht als Freigabe interpretieren. |
| -1 | Keine externe Begrenzung; weiterhin alle lokalen und vertraglichen Grenzen einhalten. |
| 0 | Aktives Null-Watt-Limit. Nicht durch Nennleistung ersetzen. |
| Positiv | Empfangene Begrenzung in W unter Berücksichtigung der lokalen Grenzen. Bei aktivem Ersatzwert dessen Herkunft anzeigen. |

Kommunikation OK ist nicht gleichbedeutend mit einem gültigen Limit. Umgekehrt bedeutet Kommunikation nicht OK nicht generell, dass ein gültiger Ersatzwert verworfen werden darf. Die Ausfalllogik muss den jeweiligen Zustand, die Gültigkeit, das Lebenszeichen und die Anlagenanforderungen gemeinsam berücksichtigen. Werte aus Einzel-Topics können kurzzeitig unterschiedlichen Publish-Durchläufen angehören; für eine zusammenhängende Auswertung den JSON-Status nutzen.

Den bisherigen Statusbaustein mit der pauschalen Bedingung `I1 <= 0` vor einem aktiven Einsatz korrigieren. An der realen Anlage weder Testvorgaben noch eine neue Logik ohne vorangehende isolierte Prüfung aktivieren. Der Nachweis der tatsächlichen Umsetzung am Netzanschlusspunkt bleibt offen.

Am 19.12.2026 wurde die Vorgängerversion 0.1.13-beta auf einem Raspberry Pi 5 mit LoxBerry 4.0.0.15 installiert und die MQTT-Ausgabe ohne Steuerbox geprüft. Alle elf Topics waren sichtbar. Beide Zustands-Topics lieferten bei nicht festgelegten Ersatzwerten `NOT_READY`. Im JSON-Status war das entsprechende Feld `betriebszustand` noch leer; diese Unstimmigkeit ist im Quellcode von 0.1.15-beta korrigiert. Es wurde keine reale Steuerbox getestet. Das anschließende lokale Upgrade auf 0.1.14-beta wurde ebenfalls geprüft: Versionsanzeige, erhaltene Einstellungen und MQTT-Lebenszeichen sind bestätigt. Eine spätere Verbindung und Erprobung von 0.1.14-beta mit dem Handwerkertool wurde vom Betreiber als erfolgreich gemeldet; ein vollständiges Testprotokoll und die reale Steuerbox fehlen. Die folgenden Ausfalltests am Zielsystem mit Gegenstelle sind daher weiterhin als Abnahmeaufgaben zu verstehen, nicht als bereits bestandene Praxistests.

Am 22.12.2026 bestanden die automatisierten Tests einschließlich Race-Detector, go vet, Linux-ARM64-Build, Modulprüfung, SHA-256-Prüfung sowie Quellcode- und Binärscan (keine bekannten Schwachstellen gefunden). Das lokale Upgrade bestätigte Versionsanzeige, erhaltene Einstellungen, aktiven SHIP-Dienst, 15 MQTT-Topics (vier bestehende Abonnements), Zustands-Code 0, Limit -2 und JSON-Zustand NOT_READY ohne gekoppelte Gegenstelle. Eine reale Steuerbox und aktive Anlagenregelung wurden nicht getestet.

## Ausfalltests und Protokoll

Führe die Tests zunächst ohne aktive Anlagenregelung durch.

| Test | Erwartung |
| --- | --- |
| SHIP-Port zum Start belegt, anschließend freigegeben | Status meldet den Startfehler. Nach Freigabe startet SHIP beim Wiederholungsversuch. |
| Ungültige oder fremde SKI | Keine autorisierten LPC-/LPP-Änderungen. |
| Aktives 0-W-Limit, anschließend Freigabe | Ausgabewerte erst `0`, dann `-1`. |
| Heartbeat-Verlust | Nach 120 s ohne Heartbeat im kontrollierten Zustand: FAILSAFE mit konfiguriertem Ersatzwert. |
| SHIP-Trennung | Kommunikationsstatus sofort ungültig; Protokollfrist seit letztem Heartbeat bleibt bestehen. |
| Ablauf einer zeitlich begrenzten Vorgabe bei frischem Heartbeat | UNLIMITED_CONTROLLED; erst nach bestätigter SPINE-Deaktivierung `-1`, sonst `-2`. |
| Nicht festgelegter Ersatzwert (`-1` in Konfiguration) | Kein SHIP-Start, Ausgaben `-2`. |
| FAILSAFE, erneuter Heartbeat ohne Limit-Schreibvorgang | Vor Ablauf der Mindestdauer weiterhin FAILSAFE. |
| MQTT-Ausfall oder Neustart des EMS | Das EMS erkennt fehlende Daten über den Watchdog und nutzt seine vorab geprüfte Ausfalllogik. |
| Retained- oder zu großer EMS-Wert | Kein neuer angezeigter Messwert und kein zugehöriger Protokolleintrag. |
| Einstellungen und SKI ändern, dann auf die nächste Live-Aktualisierung warten | Status und Zeitstempel aktualisieren sich. Die Eingaben bleiben bis zum Speichern oder Verwerfen im Browser erhalten. |
| Während eines laufenden Abrufs wiederholt auf **Status aktualisieren** klicken oder den Tab wechseln | Es läuft höchstens ein Abruf. Im Hintergrund startet kein neuer. Beim Zurückkehren wird der Status erneut abgefragt. |
| Statusdienst bei geöffneter Adminseite vorübergehend unterbrechen | Meldung erscheint. Messwerte und Zeitstempel bleiben auf dem zuletzt erfolgreichen Stand und aktualisieren sich nach Rückkehr des Dienstes. |
| Update und Neustart von LoxBerry | Identität, Kopplung, Einstellungen und CSV-Dateien bleiben erhalten. |
| Deinstallation nach Datensicherung | Der Dienst ist entfernt und der TCP-Port freigegeben. |

Die Oberfläche bietet das aktuelle und vorherige Regelprotokoll als CSV. Bei 8 MiB wird rotiert und das frühere Archiv bei der nächsten Rotation ersetzt. Eine größere Datei aus 0.1.11 bleibt bis zur folgenden Rotation als vorherige Datei abrufbar. Leistungswerte und Zeitstempel im Protokoll belegen den Empfang und die Verarbeitung von Nachrichten. Die Anlagenreaktion und die Interoperabilität sind separat zu prüfen. Für die Beta liegt kein Nachweis der Konformität nach § 14a EnWG vor.
