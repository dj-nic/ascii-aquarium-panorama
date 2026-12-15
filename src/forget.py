import json
import os
import sys
import tempfile
from pathlib import Path

import yaml


def remove_access_point(document, ssid):
    if not isinstance(document, dict):
        return False
    network = document.get("network", document)
    if not isinstance(network, dict) or not isinstance(wifis := network.get("wifis"), dict):
        return False
    changed = False
    for iface, settings in list(wifis.items()):
        if not isinstance(settings, dict):
            continue
        points = settings.get("access-points")
        if isinstance(points, dict) and ssid in points:
            del points[ssid]
            if not points:
                del wifis[iface]
            changed = True
    if changed and not wifis:
        del network["wifis"]
    return changed


def forget(ssid):
    cloud = Path("/var/lib/cloud")
    boot = Path("/boot/firmware")
    paths = [boot / "network-config", boot / "user-data",
             *Path("/etc/netplan").glob("*.yaml"), *Path("/etc/netplan").glob("*.yml"),
             *cloud.glob("seed/nocloud*/network-config"),
             *cloud.glob("instances/*/network-config.json")]
    edits = []
    for path in paths:
        if not path.is_file():
            continue
        original = path.read_text()
        is_json = path.suffix == ".json"
        if path.name == "user-data" and not original.startswith("#cloud-config"):
            continue
        try:
            data = json.loads(original) if is_json else yaml.safe_load(original)
        except (json.JSONDecodeError, yaml.YAMLError):
            raise SystemExit(f"Ungültiges Netzwerkformat in {path}.") from None
        if remove_access_point(data, ssid):
            if is_json:
                new_text = json.dumps(data, ensure_ascii=False, indent=2) + "\n"
            else:
                header = "#cloud-config\n" if path.name == "user-data" else ""
                new_text = header + yaml.safe_dump(data, sort_keys=False, allow_unicode=True)
            edits.append((path, new_text))

    for path, new_text in edits:
        mode = path.stat().st_mode & 0o777
        with tempfile.NamedTemporaryFile(mode="w", encoding="utf-8", dir=path.parent,
                                         delete=False) as handle:
            temp = Path(handle.name)
            try:
                handle.write(new_text)
                handle.flush()
                os.fchmod(handle.fileno(), mode)
                os.fsync(handle.fileno())
                os.replace(temp, path)
            finally:
                temp.unlink(missing_ok=True)
        print(f"Altes WLAN aus {path} entfernt.")


if __name__ == "__main__":
    forget(sys.stdin.read().removesuffix("\n"))
