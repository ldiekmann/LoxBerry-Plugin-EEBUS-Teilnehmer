#!/bin/sh
set -u
umask 077

restore_state() {
    parent="$5/config/plugins"
    config="$parent/$3"
    backup="$parent/.eebusbridge-upgrade-$3"
    [ -d "$backup" ] && [ -d "$config" ] || return 1
    chmod 0700 "$config" || return 1
    for name in identity.pem bridge.json eebus-regelprotokoll.csv eebus-regelprotokoll-archiv.csv; do
        if [ -f "$backup/$name" ]; then
            install -m 0600 "$backup/$name" "$config/$name" || return 1
        fi
    done
}

if ! restore_state "$@"; then
    echo "EEBUS-Konfiguration konnte nicht vollständig wiederhergestellt werden."
    exit 2
fi
