#!/bin/bash
set -euo pipefail
exec >>/boot/firmware/aquarium-setup.log 2>&1
echo "Installation startet $(date -Is)"
role=$(cat role)
[[ $role == master || $role == slave ]]
if ! nmcli -t -f TYPE connection show --active | grep -Ex '(802-3-ethernet|ethernet)' >/dev/null; then
    echo "Warte auf LAN. Neuer Versuch in 90 Sekunden."
    exit 1
fi
bash install.sh "$role"
if [[ $role == master ]]; then
    raspi-config nonint do_wifi_country DE
    cfg=/etc/ascii-hotspot/profile-uuid
    if [[ ! -s $cfg ]]; then
        read -r profile </proc/sys/kernel/random/uuid
        nmcli connection add type wifi ifname wlan0 con-name "Aquarium Telekom" \
            connection.uuid "$profile" connection.autoconnect no ssid Telekom \
            ipv4.method auto ipv4.may-fail no ipv6.method disabled
        echo "$profile" >"$cfg"
    fi
fi
nmcli radio wifi off
echo "$role" >/etc/aquawall/abgeschlossen
echo "FERTIG $role - Neustart"
touch done
systemctl disable aquawall-setup.service
sync
systemctl reboot --no-block
