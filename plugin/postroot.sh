#!/bin/sh
set -eu

install_service() {
    folder=$1
    base=$2
    case "$base" in /*) ;; *) return 1 ;; esac
    case "$base" in *[!A-Za-z0-9_./-]*) return 1 ;; esac
    case "$folder" in ""|"."|".."|*[!A-Za-z0-9_.-]*) return 1 ;; esac

    config="$base/config/plugins/$folder"
    program="$base/bin/plugins/$folder/eebus-bridge"
    unit=loxberry-eebus-bridge.service

    [ -d "$config" ] && [ -x "$program" ] || return 1
    runuser -u loxberry -- chmod 0700 "$config" || return 1

    temp=$(mktemp /etc/systemd/system/.loxberry-eebus-bridge.XXXXXX) || return 1
    trap 'rm -f -- "$temp"' EXIT HUP INT TERM
    cat > "$temp" <<UNIT || return 1
[Unit]
Description=LoxBerry EEBUS-Teilnehmer
After=network.target
StartLimitIntervalSec=60
StartLimitBurst=10

[Service]
Type=exec
User=loxberry
Group=loxberry
UMask=0077
RuntimeDirectory=loxberry-eebus-bridge
RuntimeDirectoryMode=0700
RuntimeDirectoryPreserve=no
ExecStart=$program run --config-dir $config
Restart=always
RestartSec=2s
TimeoutStopSec=15s
NoNewPrivileges=yes
PrivateTmp=yes
ProtectSystem=strict
ProtectKernelTunables=yes
ProtectKernelModules=yes
ProtectControlGroups=yes
ReadWritePaths=$config /run/loxberry-eebus-bridge
RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6 AF_NETLINK
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
UNIT
    chmod 0644 "$temp" &&
        mv -fT -- "$temp" "/etc/systemd/system/$unit" &&
        systemctl daemon-reload &&
        systemctl enable "$unit" &&
        systemctl restart "$unit" || return 1

    # Type=exec confirms the binary was launched. Wait until it initializes
    # its identity and creates the admin socket before removing any backup.
    for attempt in 1 2 3 4 5 6 7 8 9 10; do
        if systemctl is-active --quiet "$unit" &&
           runuser -u loxberry -- test -S /run/loxberry-eebus-bridge/admin.sock; then
            return 0
        fi
        sleep 1
    done
    return 1
}

if ! install_service "${3:-}" "${5:-}"; then
    echo "Der EEBUS-Dienst konnte nicht eingerichtet werden."
    exit 2
fi

# Preserve the upgrade snapshot until the replacement service starts.
backup="$5/config/plugins/.eebusbridge-upgrade-$3"
if [ -d "$backup" ]; then
    if ! runuser -u loxberry -- rm -f -- "$backup/identity.pem" "$backup/bridge.json" "$backup/eebus-regelprotokoll.csv" "$backup/eebus-regelprotokoll-archiv.csv" ||
       ! runuser -u loxberry -- rmdir -- "$backup"; then
        echo "Die lokale EEBUS-Upgrade-Sicherung konnte nicht entfernt werden."
        exit 1
    fi
fi
