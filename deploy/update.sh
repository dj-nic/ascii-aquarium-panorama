#!/bin/bash
set -euo pipefail
cd /boot/firmware/aqua-v421
exec >update.log 2>&1
cp cmdline.original ../cmdline.restore
mv -f ../cmdline.restore ../cmdline.txt
sync
grep -Eq "^slave$" /etc/aquawall/role
echo "DIGEST  master.tar.xz" | sha256sum -c -
stage=$(mktemp -d /var/lib/aqua-v421.XXXXXXXX)
tar -xJf master.tar.xz -C "$stage"
cat >/etc/systemd/system/aqua-v421.service <<EOF
[Unit]
After=multi-user.target
ConditionPathExists=!$stage/attempt
[Service]
Type=oneshot
ExecStartPre=/usr/bin/touch $stage/attempt
ExecStart=/bin/bash $stage/install-v4.sh
StandardOutput=append:/boot/firmware/aqua-v421/update.log
StandardError=inherit
[Install]
WantedBy=cloud-init.target
EOF
systemctl enable aqua-v421.service
sync
