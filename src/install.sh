#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
role=$1
[[ $role == master || $role == slave ]] || exit 2
if (( EUID != 0 )) || [[ $(uname -m) != aarch64 || ! -e /boot/firmware/cmdline.txt ]]; then
    echo "Mit sudo auf Raspberry Pi OS Trixie 64 Bit starten."
    exit 1
fi
sha256sum --check SHA256SUMS
packages=(openssl bluez rfkill python3-dbus python3-holidays python3-yaml console-setup-linux kbd v4l-utils tzdata)
if [[ $role == master ]]; then
    packages+=(ca-certificates curl chromium-headless-shell chromium-sandbox systemd-timesyncd)
fi
missing=()
for pkg in "${packages[@]}"; do
    if [[ $(dpkg-query -W -f='${db:Status-Status}' "$pkg" 2>/dev/null || true) != installed ]]; then
        missing+=("$pkg")
    fi
done
if (( ${#missing[@]} )); then
    apt-get update
    DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends "${missing[@]}"
fi
install -d /opt/aquawall /etc/aquawall /etc/ascii-aquarium /usr/local/libexec /etc/ascii-hotspot
install -m 0600 group.key /etc/aquawall/key
install -m 0755 renderer /opt/aquawall/
install -m 0644 wall.py btupdate.py release.pub online.py schedule.py clockfix.py settings.py forget.py /opt/aquawall/
if [[ ! -f /etc/aquawall/settings.json ]]; then install -m0644 settings.json /etc/aquawall/; fi
install -m 0755 aqua ascii-aquarium-tv /usr/local/bin/
install -m 0644 ascii-aquarium-guard.* /etc/systemd/system/
if [[ ! -s /etc/ascii-aquarium/bundesland ]]; then echo NI >/etc/ascii-aquarium/bundesland; fi
touch /etc/ascii-aquarium/ruhetage.txt
echo "$role" >/etc/aquawall/role
python3 boot.py
if [[ $role == master ]]; then
    if ! getent passwd ascii-hotspot >/dev/null; then
        useradd --system --no-create-home --home-dir /run/ascii-hotspot-browser --shell /usr/sbin/nologin ascii-hotspot
    fi
    install -m 0755 ascii-hotspot-portal /usr/local/libexec/
    install -m 0644 ascii-hotspot-portal.service aquawall-online.service /etc/systemd/system/
    if [[ -s /etc/ascii-hotspot/profile-uuid ]]; then
        nmcli connection modify uuid "$(cat /etc/ascii-hotspot/profile-uuid)" 802-11-wireless.ssid Telekom connection.autoconnect no
    fi
    systemctl enable --now systemd-timesyncd.service
    timedatectl set-ntp true
fi
for old in ascii-aquarium-tv.timer ascii-aquarium-noon.timer ascii-hotspot-cutoff.timer ascii-hotspot.service; do
    if systemctl is-enabled --quiet "$old" 2>/dev/null; then systemctl disable --now "$old"; fi
done
if [[ $role == slave ]] && systemctl is-enabled --quiet aquawall-online.service 2>/dev/null; then
    systemctl disable --now aquawall-online.service
fi
drop=/etc/systemd/system/ascii-aquarium.service.d/panorama.conf
if [[ -f $drop ]]; then mv "$drop" "$drop.v1"; fi
install -m 0644 ascii-aquarium.service /etc/systemd/system/
rfkill unblock bluetooth
systemctl mask getty@tty8.service
systemctl daemon-reload
systemctl enable --now bluetooth.service
systemctl enable ascii-aquarium.service ascii-aquarium-guard.timer
if [[ $role == master ]]; then systemctl enable aquawall-online.service; fi
echo "Installation fertig. Jetzt sudo reboot ausführen. Für den WLAN-Abschluss siehe Anleitung."
