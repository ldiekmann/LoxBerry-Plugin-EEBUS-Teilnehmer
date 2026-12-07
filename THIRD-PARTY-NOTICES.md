# Third-Party Notices · 0.1.12 Beta

Die [MIT-Lizenz](LICENSE) gilt für den eigenen Plugin-Code. Die folgenden Originaltexte gelten für die jeweiligen Fremdkomponenten. Im Installationsarchiv liegen die Beilagen unter `data/licenses/` und werden von LoxBerry im Plugin-Datenverzeichnis abgelegt.

## Go-Laufzeit und Standardbibliothek

Das Linux-ARM64-Programm wurde mit [Go 1.27.4](https://go.dev/dl/) statisch gebaut. Die [Lizenz](licenses/Go-1.27.4/LICENSE) und der [Patenthinweis](licenses/Go-1.27.4/PATENTS) der Go-Distribution sowie die Lizenztexte der benutzten Go-internen Vendor-Komponenten befinden sich in `licenses/Go-1.27.4/`. Diese Vendor-Versionen gehören zur Go-Distribution.

- `golang.org/x/crypto@v0.52.1-0.20260526024921-9beb694f9766`
- `golang.org/x/net@v0.55.1-0.20260731170536-c1d18010be90`
- `golang.org/x/text@v0.37.0`

## Go-Abhängigkeitsgraph

Die erste Tabelle enthält die 17 im Linux-ARM64-Binary ausgewiesenen Module. Die zweite Tabelle erfasst weitere aufgelöste Module aus dem vollständigen Go-Modulgraphen, unter anderem Test- und Werkzeugabhängigkeiten. Die Versionen wurden aus Go-Modulmetadaten und den Build-Metadaten bestimmt. Die Originalbeilagen stammen aus den jeweiligen geprüften Modularchiven.

Paho MQTT wird in diesem Paket unter der **Eclipse Distribution License 1.0** weitergegeben. Der alternative EPL-2.0-Text und das unveränderte Upstream-Notice bleiben beigefügt. Die aktuelle Version von Gorilla WebSocket steht in der folgenden Tabelle.

## Eingebundene Go-Module

| Modul und Versionsquelle | Version | Lizenz | Beilage |
| --- | --- | --- | --- |
| [github.com/eclipse/paho.mqtt.golang](https://pkg.go.dev/github.com/eclipse/paho.mqtt.golang@v1.5.2) | `v1.5.2` | EPL-2.0 oder EDL-1.0; im Paket unter EDL-1.0 | [Lizenztexte](licenses/github.com_eclipse_paho.mqtt.golang@v1.5.2/LICENSE) |
| [github.com/enbility/eebus-go](https://pkg.go.dev/github.com/enbility/eebus-go@v0.8.0) | `v0.8.0` | MIT | [Lizenztexte](licenses/github.com_enbility_eebus-go@v0.8.0/LICENSE) |
| [github.com/enbility/go-avahi](https://pkg.go.dev/github.com/enbility/go-avahi@v1.1.0) | `v1.1.0` | MIT | [Lizenztexte](licenses/github.com_enbility_go-avahi@v1.1.0/LICENSE) |
| [github.com/enbility/ship-go](https://pkg.go.dev/github.com/enbility/ship-go@v0.7.0) | `v0.7.0` | MIT | [Lizenztexte](licenses/github.com_enbility_ship-go@v0.7.0/LICENSE) |
| [github.com/enbility/spine-go](https://pkg.go.dev/github.com/enbility/spine-go@v0.8.0) | `v0.8.0` | MIT | [Lizenztexte](licenses/github.com_enbility_spine-go@v0.8.0/LICENSE) |
| [github.com/enbility/zeroconf/v3](https://pkg.go.dev/github.com/enbility/zeroconf/v3@v3.0.0) | `v3.0.0` | MIT | [Lizenztexte](licenses/github.com_enbility_zeroconf_v3@v3.0.0/LICENSE) |
| [github.com/godbus/dbus/v5](https://pkg.go.dev/github.com/godbus/dbus/v5@v5.2.2) | `v5.2.2` | BSD-2-Clause | [Lizenztexte](licenses/github.com_godbus_dbus_v5@v5.2.2/LICENSE) |
| [github.com/golanguzb70/lrucache](https://pkg.go.dev/github.com/golanguzb70/lrucache@v1.2.0) | `v1.2.0` | MIT | [Lizenztexte](licenses/github.com_golanguzb70_lrucache@v1.2.0/LICENSE) |
| [github.com/gorilla/websocket](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.4-0.20240701034025-d67f41855da4) | `v1.5.4-0.20240701034025-d67f41855da4` | BSD-2-Clause | [Lizenztexte](licenses/github.com_gorilla_websocket@v1.5.4-0.20240701034025-d67f41855da4/LICENSE) |
| [github.com/govalues/decimal](https://pkg.go.dev/github.com/govalues/decimal@v0.1.36) | `v0.1.36` | MIT | [Lizenztexte](licenses/github.com_govalues_decimal@v0.1.36/LICENSE) |
| [github.com/miekg/dns](https://pkg.go.dev/github.com/miekg/dns@v1.1.74) | `v1.1.74` | BSD-3-Clause | [Lizenztexte](licenses/github.com_miekg_dns@v1.1.74/LICENSE) |
| [github.com/rickb777/period](https://pkg.go.dev/github.com/rickb777/period@v1.0.22) | `v1.0.22` | BSD-3-Clause | [Lizenztexte](licenses/github.com_rickb777_period@v1.0.22/LICENSE) |
| [github.com/rickb777/plural](https://pkg.go.dev/github.com/rickb777/plural@v1.4.7) | `v1.4.7` | BSD-3-Clause | [Lizenztexte](licenses/github.com_rickb777_plural@v1.4.7/LICENSE) |
| [gitlab.com/c0b/go-ordered-json](https://pkg.go.dev/gitlab.com/c0b/go-ordered-json@v0.0.0-20201030195603-febf46534d5a) | `v0.0.0-20201030195603-febf46534d5a` | MIT | [Lizenztexte](licenses/gitlab.com_c0b_go-ordered-json@v0.0.0-20201030195603-febf46534d5a/LICENSE) |
| [golang.org/x/net](https://pkg.go.dev/golang.org/x/net@v0.63.0) | `v0.63.0` | BSD-3-Clause | [Lizenztexte](licenses/golang.org_x_net@v0.63.0/LICENSE) |
| [golang.org/x/sync](https://pkg.go.dev/golang.org/x/sync@v0.23.0) | `v0.23.0` | BSD-3-Clause | [Lizenztexte](licenses/golang.org_x_sync@v0.23.0/LICENSE) |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys@v0.50.0) | `v0.50.0` | BSD-3-Clause | [Lizenztexte](licenses/golang.org_x_sys@v0.50.0/LICENSE) |
## Weitere aufgelöste Go-Module

| Modul und Versionsquelle | Version | Lizenz | Beilage |
| --- | --- | --- | --- |
| [github.com/davecgh/go-spew](https://pkg.go.dev/github.com/davecgh/go-spew@v1.1.1) | `v1.1.1` | ISC | [Lizenztexte](licenses/github.com_davecgh_go-spew@v1.1.1/LICENSE) |
| [github.com/google/go-cmp](https://pkg.go.dev/github.com/google/go-cmp@v0.7.0) | `v0.7.0` | BSD-3-Clause | [Lizenztexte](licenses/github.com_google_go-cmp@v0.7.0/LICENSE) |
| [github.com/magefile/mage](https://pkg.go.dev/github.com/magefile/mage@v1.15.0) | `v1.15.0` | Apache-2.0 | [Lizenztexte](licenses/github.com_magefile_mage@v1.15.0/LICENSE) |
| [github.com/petermattis/goid](https://pkg.go.dev/github.com/petermattis/goid@v0.0.0-20240813172612-4fcff4a6cae7) | `v0.0.0-20240813172612-4fcff4a6cae7` | Apache-2.0 | [Lizenztexte](licenses/github.com_petermattis_goid@v0.0.0-20240813172612-4fcff4a6cae7/LICENSE) |
| [github.com/pmezard/go-difflib](https://pkg.go.dev/github.com/pmezard/go-difflib@v1.0.0) | `v1.0.0` | BSD-2-Clause | [Lizenztexte](licenses/github.com_pmezard_go-difflib@v1.0.0/LICENSE) |
| [github.com/rickb777/expect](https://pkg.go.dev/github.com/rickb777/expect@v1.0.6) | `v1.0.6` | MIT | [Lizenztexte](licenses/github.com_rickb777_expect@v1.0.6/LICENSE) |
| [github.com/sasha-s/go-deadlock](https://pkg.go.dev/github.com/sasha-s/go-deadlock@v0.3.5) | `v0.3.5` | Apache-2.0 | [Lizenztexte](licenses/github.com_sasha-s_go-deadlock@v0.3.5/LICENSE) |
| [github.com/stretchr/objx](https://pkg.go.dev/github.com/stretchr/objx@v0.5.3) | `v0.5.3` | MIT | [Lizenztexte](licenses/github.com_stretchr_objx@v0.5.3/LICENSE) |
| [github.com/stretchr/testify](https://pkg.go.dev/github.com/stretchr/testify@v1.11.1) | `v1.11.1` | MIT | [Lizenztexte](licenses/github.com_stretchr_testify@v1.11.1/LICENSE) |
| [go.uber.org/mock](https://pkg.go.dev/go.uber.org/mock@v0.6.0) | `v0.6.0` | Apache-2.0 | [Lizenztexte](licenses/go.uber.org_mock@v0.6.0/LICENSE) |
| [golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto@v0.59.0) | `v0.59.0` | BSD-3-Clause | [Lizenztexte](licenses/golang.org_x_crypto@v0.59.0/LICENSE) |
| [golang.org/x/exp/event](https://pkg.go.dev/golang.org/x/exp/event@v0.0.0-20220217172124-1812c5b45e43) | `v0.0.0-20220217172124-1812c5b45e43` | BSD-3-Clause | [Lizenztexte](licenses/golang.org_x_exp_event@v0.0.0-20220217172124-1812c5b45e43/LICENSE) |
| [golang.org/x/exp/jsonrpc2](https://pkg.go.dev/golang.org/x/exp/jsonrpc2@v0.0.0-20240909161429-701f63a606c0) | `v0.0.0-20240909161429-701f63a606c0` | BSD-3-Clause | [Lizenztexte](licenses/golang.org_x_exp_jsonrpc2@v0.0.0-20240909161429-701f63a606c0/LICENSE) |
| [golang.org/x/mod](https://pkg.go.dev/golang.org/x/mod@v0.38.0) | `v0.38.0` | BSD-3-Clause | [Lizenztexte](licenses/golang.org_x_mod@v0.38.0/LICENSE) |
| [golang.org/x/term](https://pkg.go.dev/golang.org/x/term@v0.48.0) | `v0.48.0` | BSD-3-Clause | [Lizenztexte](licenses/golang.org_x_term@v0.48.0/LICENSE) |
| [golang.org/x/text](https://pkg.go.dev/golang.org/x/text@v0.44.0) | `v0.44.0` | BSD-3-Clause | [Lizenztexte](licenses/golang.org_x_text@v0.44.0/LICENSE) |
| [golang.org/x/tools](https://pkg.go.dev/golang.org/x/tools@v0.48.0) | `v0.48.0` | BSD-3-Clause | [Lizenztexte](licenses/golang.org_x_tools@v0.48.0/LICENSE) |
| [golang.org/x/xerrors](https://pkg.go.dev/golang.org/x/xerrors@v0.0.0-20200804184101-5ec99f83aff1) | `v0.0.0-20200804184101-5ec99f83aff1` | BSD-3-Clause | [Lizenztexte](licenses/golang.org_x_xerrors@v0.0.0-20200804184101-5ec99f83aff1/LICENSE) |
| [gopkg.in/yaml.v3](https://pkg.go.dev/gopkg.in/yaml.v3@v3.0.1) | `v3.0.1` | MIT und Apache-2.0 je nach Datei | [Lizenztexte](licenses/gopkg.in_yaml.v3@v3.0.1/LICENSE) |

## Plattform und Projektmaterial

`LoxBerry::Web`, Perl, Apache/CGI und systemd stammen vom Zielsystem. Das Paket enthält dazu das eigene CGI und die eigenen Installationsskripte. Das CGI verwendet die dokumentierte LoxBerry-Schnittstelle. Das [LoxBerry-Beispielplugin](https://github.com/mschlenstedt/LoxBerry-Plugin-SamplePlugin-V4/tree/8d665d3d902cfc56b9bf377624dd434e187c0045) diente beim Herkunftsabgleich als Vergleichsquelle.

Die Bilddateien stammen aus dem bereitgestellten 0.1.11-Paket. Die Lizenzangabe für den Plugin-Code enthält keine Aussage zur Markenfreigabe.
