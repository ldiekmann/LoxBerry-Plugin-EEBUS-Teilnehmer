#!/bin/sh
set -eu
unit=loxberry-eebus-bridge.service
path="/etc/systemd/system/$unit"
if [ -f "$path" ]; then
    expected="ExecStart=$5/bin/plugins/$3/eebus-bridge run --config-dir $5/config/plugins/$3"
    if grep -Fxq -- "$expected" "$path"; then
        if ! systemctl disable --now "$unit" ||
           ! rm -f -- "$path" ||
           ! systemctl daemon-reload; then
            echo "Der EEBUS-Dienst konnte nicht vollständig entfernt werden."
            exit 2
        fi
    fi
fi

backup="$5/config/plugins/.eebusbridge-upgrade-$3"
if [ -d "$backup" ]; then
    if ! runuser -u loxberry -- rm -f -- "$backup/identity.pem" "$backup/bridge.json" "$backup/eebus-regelprotokoll.csv" "$backup/eebus-regelprotokoll-archiv.csv" ||
       ! runuser -u loxberry -- rmdir -- "$backup"; then
        echo "Die lokale EEBUS-Upgrade-Sicherung konnte nicht entfernt werden."
        exit 1
    fi
fi
