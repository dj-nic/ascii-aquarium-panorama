#!/bin/bash
set -euo pipefail
cd /boot/firmware/aquawall-init
exec >>/boot/firmware/aquarium-setup.log 2>&1
[[ $1 == master || $1 == slave ]]
printf '%s  package.zip\n' "$2" | sha256sum -c -
install -d -m 0700 /var/lib/aquawall-setup
python3 -m zipfile -e package.zip /var/lib/aquawall-setup
install -m 0700 setup.sh /var/lib/aquawall-setup/
install -m 0644 aquawall-setup.service /etc/systemd/system/
echo "$1" >/var/lib/aquawall-setup/role
systemctl daemon-reload
systemctl enable aquawall-setup.service
systemctl start --no-block aquawall-setup.service
