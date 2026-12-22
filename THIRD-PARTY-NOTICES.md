# Third-Party Notices · 0.1.15-beta

Die [MIT-Lizenz](LICENSE) gilt für den eigenen Plugin-Code. Die unten verlinkten unveränderten Lizenztexte stammen aus den per Go-Modulchecksumme geprüften Originalmodulen bzw. der beim Build verwendeten Go-Distribution.
Im Installationsarchiv liegen die Beilagen unter `data/licenses/`.

## Go-Laufzeit und Standardbibliothek

Die statische Linux-ARM64-Datei wurde mit [go1.27.5](https://go.dev/dl/) gebaut. Originaltexte: [LICENSE](licenses/Go-1.27.5/LICENSE), [PATENTS](licenses/Go-1.27.5/PATENTS).
Die Go-internen Vendor-Beilagen stammen aus derselben Distribution; [Modulverzeichnis](licenses/Go-1.27.5/vendor/modules.txt). Die Tabelle enthält alle Vendor-Module dieser Distribution, nicht nur tatsächlich gelinkte Packages.

| Modul | Version | Originaltexte |
| --- | --- | --- |
| [golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto@v0.52.1-0.20260526024921-9beb694f9766) | `v0.52.1-0.20260526024921-9beb694f9766` | [LICENSE](licenses/Go-1.27.5/vendor/golang.org/x/crypto/LICENSE), [PATENTS](licenses/Go-1.27.5/vendor/golang.org/x/crypto/PATENTS) |
| [golang.org/x/net](https://pkg.go.dev/golang.org/x/net@v0.55.1-0.20261201025511-4a8894ccf416) | `v0.55.1-0.20261201025511-4a8894ccf416` | [LICENSE](licenses/Go-1.27.5/vendor/golang.org/x/net/LICENSE), [PATENTS](licenses/Go-1.27.5/vendor/golang.org/x/net/PATENTS) |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys@v0.45.0) | `v0.45.0` | [LICENSE](licenses/Go-1.27.5/vendor/golang.org/x/sys/LICENSE), [PATENTS](licenses/Go-1.27.5/vendor/golang.org/x/sys/PATENTS) |
| [golang.org/x/text](https://pkg.go.dev/golang.org/x/text@v0.37.0) | `v0.37.0` | [LICENSE](licenses/Go-1.27.5/vendor/golang.org/x/text/LICENSE), [PATENTS](licenses/Go-1.27.5/vendor/golang.org/x/text/PATENTS) |

## Go-Abhängigkeitsgraph

Die erste Tabelle enthält die im ARM64-Binary ausgewiesenen Module. Die zweite enthält die weiteren aufgelösten Module (z. B. Test- und Werkzeugabhängigkeiten). Die Originaltexte sind maßgeblich; die Sammlung ist keine eigenständige juristische Lizenzklassifikation.
Paho MQTT wird wie bisher unter der Eclipse Distribution License 1.0 weitergegeben; der alternative EPL-2.0-Text und das Upstream-Notice bleiben beigefügt.

## Eingebundene Go-Module

| Modul und Versionsquelle | Version | Originaltexte |
| --- | --- | --- |
| [github.com/eclipse/paho.mqtt.golang](https://pkg.go.dev/github.com/eclipse/paho.mqtt.golang@v1.5.2) | `v1.5.2` | [LICENSE](licenses/github.com_eclipse_paho.mqtt.golang@v1.5.2/LICENSE), [NOTICE.md](licenses/github.com_eclipse_paho.mqtt.golang@v1.5.2/NOTICE.md), [edl-v10](licenses/github.com_eclipse_paho.mqtt.golang@v1.5.2/edl-v10), [epl-v20](licenses/github.com_eclipse_paho.mqtt.golang@v1.5.2/epl-v20) |
| [github.com/enbility/go-avahi](https://pkg.go.dev/github.com/enbility/go-avahi@v1.1.0) | `v1.1.0` | [LICENSE](licenses/github.com_enbility_go-avahi@v1.1.0/LICENSE) |
| [github.com/evcc-io/eebus-go](https://pkg.go.dev/github.com/evcc-io/eebus-go@v1.0.1) | `v1.0.1` | [LICENSE](licenses/github.com_evcc-io_eebus-go@v1.0.1/LICENSE) |
| [github.com/evcc-io/ship-go](https://pkg.go.dev/github.com/evcc-io/ship-go@v1.0.0) | `v1.0.0` | [LICENSE](licenses/github.com_evcc-io_ship-go@v1.0.0/LICENSE) |
| [github.com/evcc-io/spine-go](https://pkg.go.dev/github.com/evcc-io/spine-go@v1.0.1) | `v1.0.1` | [LICENSE](licenses/github.com_evcc-io_spine-go@v1.0.1/LICENSE) |
| [github.com/evcc-io/zeroconf/v3](https://pkg.go.dev/github.com/evcc-io/zeroconf/v3@v3.1.0) | `v3.1.0` | [LICENSE](licenses/github.com_evcc-io_zeroconf_v3@v3.1.0/LICENSE) |
| [github.com/godbus/dbus/v5](https://pkg.go.dev/github.com/godbus/dbus/v5@v5.2.2) | `v5.2.2` | [LICENSE](licenses/github.com_godbus_dbus_v5@v5.2.2/LICENSE) |
| [github.com/golanguzb70/lrucache](https://pkg.go.dev/github.com/golanguzb70/lrucache@v1.2.0) | `v1.2.0` | [LICENSE](licenses/github.com_golanguzb70_lrucache@v1.2.0/LICENSE) |
| [github.com/gorilla/websocket](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.4-0.20240701034025-d67f41855da4) | `v1.5.4-0.20240701034025-d67f41855da4` | [AUTHORS](licenses/github.com_gorilla_websocket@v1.5.4-0.20240701034025-d67f41855da4/AUTHORS), [LICENSE](licenses/github.com_gorilla_websocket@v1.5.4-0.20240701034025-d67f41855da4/LICENSE) |
| [github.com/govalues/decimal](https://pkg.go.dev/github.com/govalues/decimal@v0.1.36) | `v0.1.36` | [LICENSE](licenses/github.com_govalues_decimal@v0.1.36/LICENSE) |
| [github.com/miekg/dns](https://pkg.go.dev/github.com/miekg/dns@v1.1.74) | `v1.1.74` | [AUTHORS](licenses/github.com_miekg_dns@v1.1.74/AUTHORS), [CONTRIBUTORS](licenses/github.com_miekg_dns@v1.1.74/CONTRIBUTORS), [COPYRIGHT](licenses/github.com_miekg_dns@v1.1.74/COPYRIGHT), [LICENSE](licenses/github.com_miekg_dns@v1.1.74/LICENSE) |
| [github.com/rickb777/period](https://pkg.go.dev/github.com/rickb777/period@v1.0.22) | `v1.0.22` | [LICENSE](licenses/github.com_rickb777_period@v1.0.22/LICENSE) |
| [github.com/rickb777/plural](https://pkg.go.dev/github.com/rickb777/plural@v1.4.7) | `v1.4.7` | [LICENSE](licenses/github.com_rickb777_plural@v1.4.7/LICENSE) |
| [gitlab.com/c0b/go-ordered-json](https://pkg.go.dev/gitlab.com/c0b/go-ordered-json@v0.0.0-20201030195603-febf46534d5a) | `v0.0.0-20201030195603-febf46534d5a` | [LICENSE](licenses/gitlab.com_c0b_go-ordered-json@v0.0.0-20201030195603-febf46534d5a/LICENSE) |
| [golang.org/x/net](https://pkg.go.dev/golang.org/x/net@v0.64.0) | `v0.64.0` | [LICENSE](licenses/golang.org_x_net@v0.64.0/LICENSE), [PATENTS](licenses/golang.org_x_net@v0.64.0/PATENTS) |
| [golang.org/x/sync](https://pkg.go.dev/golang.org/x/sync@v0.23.0) | `v0.23.0` | [LICENSE](licenses/golang.org_x_sync@v0.23.0/LICENSE), [PATENTS](licenses/golang.org_x_sync@v0.23.0/PATENTS) |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys@v0.50.0) | `v0.50.0` | [LICENSE](licenses/golang.org_x_sys@v0.50.0/LICENSE), [PATENTS](licenses/golang.org_x_sys@v0.50.0/PATENTS) |

## Weitere aufgelöste Go-Module

| Modul und Versionsquelle | Version | Originaltexte |
| --- | --- | --- |
| [github.com/davecgh/go-spew](https://pkg.go.dev/github.com/davecgh/go-spew@v1.1.1) | `v1.1.1` | [LICENSE](licenses/github.com_davecgh_go-spew@v1.1.1/LICENSE) |
| [github.com/google/go-cmp](https://pkg.go.dev/github.com/google/go-cmp@v0.7.0) | `v0.7.0` | [LICENSE](licenses/github.com_google_go-cmp@v0.7.0/LICENSE) |
| [github.com/magefile/mage](https://pkg.go.dev/github.com/magefile/mage@v1.15.0) | `v1.15.0` | [LICENSE](licenses/github.com_magefile_mage@v1.15.0/LICENSE), [LICENSE.md](licenses/github.com_magefile_mage@v1.15.0/site/themes/learn/LICENSE.md), [LICENSE.md](licenses/github.com_magefile_mage@v1.15.0/site/themes/learn/exampleSite/LICENSE.md), [notice.en.md](licenses/github.com_magefile_mage@v1.15.0/site/themes/learn/exampleSite/content/shortcodes/notice.en.md), [notice.fr.md](licenses/github.com_magefile_mage@v1.15.0/site/themes/learn/exampleSite/content/shortcodes/notice.fr.md), [notice.html](licenses/github.com_magefile_mage@v1.15.0/site/themes/learn/layouts/shortcodes/notice.html) |
| [github.com/petermattis/goid](https://pkg.go.dev/github.com/petermattis/goid@v0.0.0-20240813172612-4fcff4a6cae7) | `v0.0.0-20240813172612-4fcff4a6cae7` | [LICENSE](licenses/github.com_petermattis_goid@v0.0.0-20240813172612-4fcff4a6cae7/LICENSE) |
| [github.com/pmezard/go-difflib](https://pkg.go.dev/github.com/pmezard/go-difflib@v1.0.0) | `v1.0.0` | [LICENSE](licenses/github.com_pmezard_go-difflib@v1.0.0/LICENSE) |
| [github.com/rickb777/expect](https://pkg.go.dev/github.com/rickb777/expect@v1.0.6) | `v1.0.6` | [LICENSE](licenses/github.com_rickb777_expect@v1.0.6/LICENSE) |
| [github.com/sasha-s/go-deadlock](https://pkg.go.dev/github.com/sasha-s/go-deadlock@v0.3.5) | `v0.3.5` | [LICENSE](licenses/github.com_sasha-s_go-deadlock@v0.3.5/LICENSE) |
| [github.com/stretchr/objx](https://pkg.go.dev/github.com/stretchr/objx@v0.5.3) | `v0.5.3` | [LICENSE](licenses/github.com_stretchr_objx@v0.5.3/LICENSE) |
| [github.com/stretchr/testify](https://pkg.go.dev/github.com/stretchr/testify@v1.11.1) | `v1.11.1` | [LICENSE](licenses/github.com_stretchr_testify@v1.11.1/LICENSE) |
| [go.uber.org/mock](https://pkg.go.dev/go.uber.org/mock@v0.6.0) | `v0.6.0` | [AUTHORS](licenses/go.uber.org_mock@v0.6.0/AUTHORS), [LICENSE](licenses/go.uber.org_mock@v0.6.0/LICENSE) |
| [golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto@v0.60.0) | `v0.60.0` | [LICENSE](licenses/golang.org_x_crypto@v0.60.0/LICENSE), [PATENTS](licenses/golang.org_x_crypto@v0.60.0/PATENTS) |
| [golang.org/x/mod](https://pkg.go.dev/golang.org/x/mod@v0.38.0) | `v0.38.0` | [LICENSE](licenses/golang.org_x_mod@v0.38.0/LICENSE), [PATENTS](licenses/golang.org_x_mod@v0.38.0/PATENTS) |
| [golang.org/x/term](https://pkg.go.dev/golang.org/x/term@v0.48.0) | `v0.48.0` | [LICENSE](licenses/golang.org_x_term@v0.48.0/LICENSE), [PATENTS](licenses/golang.org_x_term@v0.48.0/PATENTS) |
| [golang.org/x/text](https://pkg.go.dev/golang.org/x/text@v0.44.0) | `v0.44.0` | [LICENSE](licenses/golang.org_x_text@v0.44.0/LICENSE), [PATENTS](licenses/golang.org_x_text@v0.44.0/PATENTS) |
| [golang.org/x/tools](https://pkg.go.dev/golang.org/x/tools@v0.48.0) | `v0.48.0` | [LICENSE](licenses/golang.org_x_tools@v0.48.0/LICENSE), [PATENTS](licenses/golang.org_x_tools@v0.48.0/PATENTS) |
| [gopkg.in/yaml.v3](https://pkg.go.dev/gopkg.in/yaml.v3@v3.0.1) | `v3.0.1` | [LICENSE](licenses/gopkg.in_yaml.v3@v3.0.1/LICENSE), [NOTICE](licenses/gopkg.in_yaml.v3@v3.0.1/NOTICE) |

## Plattform und Projektmaterial

`LoxBerry::Web`, Perl, Apache/CGI und systemd stammen vom Zielsystem. Das Paket enthält dazu das eigene CGI und die eigenen Installationsskripte. Das [LoxBerry-Beispielplugin](https://github.com/mschlenstedt/LoxBerry-Plugin-SamplePlugin-V4/tree/8d665d3d902cfc56b9bf377624dd434e187c0045) diente beim Herkunftsabgleich als Vergleichsquelle.
Die Bilddateien stammen aus dem bereitgestellten 0.1.11-Paket. Die Lizenzangabe für den Plugin-Code enthält keine Aussage zur Markenfreigabe.
