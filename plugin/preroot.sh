#!/bin/sh
set -eu
if [ "$(uname -m)" != aarch64 ] || [ "$(uname -s)" != Linux ]; then
    echo "EEBUS-Teilnehmer benötigt Linux ARM64 (aarch64)."
    exit 2
fi
if [ ! -d /run/systemd/system ] || ! command -v systemctl >/dev/null; then
    echo "EEBUS-Teilnehmer benötigt eine laufende systemd-Instanz."
    exit 2
fi

unit=loxberry-eebus-bridge.service
path="/etc/systemd/system/$unit"
if [ -f "$path" ]; then
    expected="ExecStart=$5/bin/plugins/$3/eebus-bridge run --config-dir $5/config/plugins/$3"
    if ! grep -Fxq -- "$expected" "$path"; then
        echo "Es gibt bereits einen EEBUS-Teilnehmer in einem anderen Plugin-Ordner."
        exit 2
    fi
    if ! systemctl stop "$unit"; then
        echo "Der bisherige EEBUS-Dienst konnte für das Upgrade nicht beendet werden."
        exit 2
    fi
fi
