#!/bin/bash
set -euo pipefail
if (( EUID != 0 )); then echo 'Bitte lokal mit sudo ausführen.'; exit 1; fi
role=$(cat /etc/aquawall/role)
[[ $role == master || $role == slave ]] || exit 1
cfg=/etc/ascii-hotspot/profile-uuid
if [[ -f /etc/aquawall/abgeschlossen && $(cat /etc/aquawall/abgeschlossen) == "$role" ]]; then
    echo "WLAN-Abschluss für $role bereits erfolgt."
    exit 0
fi
active=$(nmcli -t --escape no -f UUID,DEVICE connection show --active | awk -F: '$2 == "wlan0" {print $1}')
old=""
if [[ -n $active && $active != -- ]]; then
    old=$(nmcli --escape no -g 802-11-wireless.ssid connection show uuid "$active")
fi
if [[ ( -z $old || $old == Telekom ) && ! -s $cfg ]]; then
    echo "Bitte zuerst das zu entfernende Einrichtungs-WLAN verbinden."
    exit 1
fi
if [[ $role == master && ! -s $cfg ]]; then
    read -r profile </proc/sys/kernel/random/uuid
    nmcli connection add type wifi ifname wlan0 con-name "Aquarium Telekom" \
      connection.uuid "$profile" connection.autoconnect no ssid Telekom \
      ipv4.method auto ipv4.may-fail no ipv6.method disabled
    echo "$profile" >"$cfg"
fi
if [[ -n $old && $old != Telekom ]]; then
    printf '%s\n' "$old" | python3 /opt/aquawall/forget.py
fi
forget=()
profiles=$(nmcli -t --escape no -f UUID,TYPE connection show)
while IFS=: read -r uuid kind; do
    [[ $kind == 802-11-wireless || $kind == wifi ]] || continue
    saved=$(nmcli --escape no -g 802-11-wireless.ssid connection show uuid "$uuid")
    if [[ -n $old && $old != Telekom && $saved == "$old" ]]; then
        forget+=("$uuid")
    else
        nmcli connection modify uuid "$uuid" connection.autoconnect no
    fi
done <<<"$profiles"
systemd-run --quiet --wait --collect --expand-environment=no /bin/bash -ec '
    nmcli radio wifi off
    for uuid in "$@"; do nmcli connection delete uuid "$uuid"; done
    cat /etc/aquawall/role >/etc/aquawall/abgeschlossen
' cleanup "${forget[@]}"
echo 'Abschluss erfolgreich. Jetzt sudo reboot ausführen.'
