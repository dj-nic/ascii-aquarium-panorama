#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
role=$(cat /etc/aquawall/role)
[[ $role =~ ^(master|slave)$ && $(uname -m) == aarch64 ]]
exec 9>/run/aquawall-update.lock
flock -n 9
sha256sum -c SHA256SUMS
python3 -B -c 'import online,wall,schedule,clockfix'
echo '{"Count":1}' | ./renderer render | wc -c | grep -qx 14400
backup=$(mktemp -d /var/backups/aquawall-v4.XXXXXXXX)
echo "Backup $backup"
units=(ascii-aquarium.service)
targets=(/opt/aquawall/{renderer,btupdate.py,release.pub,wall.py,schedule.py,online.py,clockfix.py,settings.py} /etc/systemd/system/ascii-aquarium.service /usr/local/bin/aqua)
if [[ $role == master ]]; then
    units+=(aquawall-online.service)
    targets+=(/etc/systemd/system/aquawall-online.service /usr/local/libexec/ascii-hotspot-portal)
fi
targets+=(/etc/aquawall/settings.json)
for f in "${targets[@]}"; do
    if [[ -f $f ]]; then cp -a "$f" "$backup/"; fi
done
# Keep the deployed weather location on upgrades.
python3 - <<'PY'
import re,pathlib
import json
settings=pathlib.Path("/etc/aquawall/settings.json")
if settings.exists():
    config=json.loads(settings.read_text())
    if not pathlib.Path("/opt/aquawall/btupdate.py").exists():
        config["scale"]=150
    pathlib.Path("settings.json").write_text(json.dumps(config)+"\n")
p=pathlib.Path("online.py")
old=pathlib.Path("/opt/aquawall/online.py").read_text()
pattern=r"latitude=-?[0-9.]+&longitude=-?[0-9.]+"
m=re.search(pattern,old)
if m: p.write_text(re.sub(pattern,m.group(),p.read_text()))
PY
rollback(){
    trap - EXIT
    set +e
    if [[ -d $backup/release ]]; then cp -a "$backup/release/." /var/lib/aquawall/release/; fi
    echo "Fehler, stelle $backup wieder her"
    for f in "${targets[@]}"; do
        if [[ -f $backup/${f##*/} ]]; then cp -af "$backup/${f##*/}" "$f"; fi
    done
    systemctl daemon-reload
    systemctl restart "${units[@]}"
    exit 1
}
{
 echo '#!/bin/bash'
 echo 'set -eu'
 declare -p targets units backup
 echo 'for f in "${targets[@]}"; do if [[ -f $backup/${f##*/} ]]; then cp -af "$backup/${f##*/}" "$f"; fi; done'
 echo 'if [[ -d $backup/release ]]; then cp -a "$backup/release/." /var/lib/aquawall/release/; fi'
 echo 'systemctl daemon-reload'
 echo 'systemctl restart "${units[@]}"'
} > "$backup/restore.sh"
command -v openssl >/dev/null
if [[ $role == master ]]; then
    cache=/var/lib/aquawall/release
    if [[ -d $cache ]]; then cp -a "$cache" "$backup/release"; fi
    install -d -m 0700 "$cache"
    install -m 0600 manifest signature payload.tar.xz "$cache/"
fi
trap rollback EXIT
for f in "${targets[@]}"; do
    mode=0644
    case "$f" in */aqua|*/renderer|*/ascii-hotspot-portal) mode=0755;; esac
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
pgrep -P "$pid" -f "^/opt/aquawall/renderer render" >/dev/null
ln -sfn "$backup" /var/backups/aquawall-last
trap - EXIT
echo "Panorama 4.3.1 aktiv"
