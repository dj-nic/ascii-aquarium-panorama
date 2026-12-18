#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
[[ $(cat /etc/aquawall/role) == master && $(uname -m) == aarch64 ]]
exec 9>/run/aquawall-update.lock
flock -n 9
sha256sum -c SHA256SUMS
python3 -B -c 'import online,wall,schedule,clockfix'
echo '{"Count":1}' | ./renderer render | wc -c | grep -qx 7920
backup=$(mktemp -d /var/backups/aquawall-v3.XXXXXXXX)
echo "Backup $backup"
units=(ascii-aquarium.service aquawall-online.service)
targets=(/opt/aquawall/{renderer,wall.py,schedule.py,online.py,clockfix.py} /etc/systemd/system/{ascii-aquarium.service,aquawall-online.service} /usr/local/libexec/ascii-hotspot-portal)
for f in "${targets[@]}"; do
    if [[ -f $f ]]; then cp -a "$f" "$backup/"; fi
done
# Keep the deployed weather location on upgrades.
python3 - <<'PY'
import re,pathlib
p=pathlib.Path("online.py")
old=pathlib.Path("/opt/aquawall/online.py").read_text()
pattern=r"latitude=-?[0-9.]+&longitude=-?[0-9.]+"
m=re.search(pattern,old)
if m: p.write_text(re.sub(pattern,m.group(),p.read_text()))
PY
rollback(){
    trap - EXIT
    set +e
    echo "Fehler, stelle $backup wieder her"
    for f in "${targets[@]}"; do
        if [[ -f $backup/${f##*/} ]]; then cp -af "$backup/${f##*/}" "$f"; fi
    done
    systemctl daemon-reload
    systemctl restart "${units[@]}"
    exit 1
}
trap rollback EXIT
for f in "${targets[@]}"; do
    mode=0644
    case "$f" in */renderer|*/ascii-hotspot-portal) mode=0755;; esac
    install -m "$mode" "${f##*/}" "$f.new"
    mv -f "$f.new" "$f"
done
systemctl daemon-reload
systemctl restart "${units[@]}"
pid=$(systemctl show -p MainPID --value ascii-aquarium)
sleep 22
for unit in "${units[@]}"; do
    systemctl is-active --quiet "$unit"
    [[ $(systemctl show -p NRestarts --value "$unit") == 0 ]]
done
[[ "$pid" != 0 && $(systemctl show -p MainPID --value ascii-aquarium) == "$pid" ]]
pgrep -P "$pid" -x renderer >/dev/null
trap - EXIT
echo "Panorama 3 aktiv"
