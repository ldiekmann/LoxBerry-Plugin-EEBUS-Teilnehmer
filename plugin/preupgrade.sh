#!/bin/sh
set -u
umask 077

backup_state() {
    parent="$5/config/plugins"
    previous="$parent/$3"
    backup="$parent/.eebusbridge-upgrade-$3"
    # Retain the original snapshot if LoxBerry is retrying a failed upgrade.
    if [ -d "$backup" ]; then
        return 0
    fi
    stage=$(mktemp -d "$parent/.eebusbridge-stage.XXXXXX") || return 1
    trap 'rm -f -- "$stage/identity.pem" "$stage/bridge.json" "$stage/eebus-regelprotokoll.csv" "$stage/eebus-regelprotokoll-archiv.csv"; rmdir -- "$stage"' EXIT
    for name in identity.pem bridge.json eebus-regelprotokoll.csv eebus-regelprotokoll-archiv.csv; do
        if [ -f "$previous/$name" ]; then
            install -m 0600 "$previous/$name" "$stage/$name" || return 1
        fi
    done
    mv -T -- "$stage" "$backup" || return 1
    trap - EXIT
}

if ! backup_state "$@"; then
    echo "Sicherung der EEBUS-Konfiguration vor dem Upgrade fehlgeschlagen."
    exit 2
fi
