from pathlib import Path
import hashlib
import secrets
from zipfile import ZipFile, ZIP_DEFLATED

src = Path(__file__).resolve().parent
build = src.parent
out = build / "outputs"
out.mkdir(exist_ok=True)
key = build / "group.key"
if not key.exists():
    key.touch(mode=0o600, exist_ok=False)
    with key.open("wb") as file:
        file.write(secrets.token_bytes(32))
if key.stat().st_size != 32:
    raise ValueError("Gruppenschlüssel muss 32 Bytes lang sein")

sources = {p.name:p.read_bytes() for p in src.iterdir()
           if p.is_file() and not p.name.startswith(".") and
           (p.suffix in {".py",".go",".mod",".sh",".ps1",".service",".timer",".html",".md"}
            or p.name in {"aqua","release.pub","settings.json","COPYING","ascii-aquarium-tv","ascii-hotspot-portal"})}
(out / "Anleitung-Panorama.md").write_bytes(sources["Anleitung.md"])
for role in ["master","slave","vorschau"]:
    files = {name:sources[name] for name in ("Anleitung.md","COPYING")}
    if role == "vorschau":
        files["Vorschau.exe"] = (build/"Vorschau.exe").read_bytes()
    else:
        for name, data in sources.items():
            if name in {"aqua","release.pub","settings.json","settings.py","btupdate.py","wall.py","online.py","schedule.py","clockfix.py","boot.py","forget.py","install.sh",
                        "abschluss.sh",f"install-{role}.sh","ascii-aquarium-tv","ascii-hotspot-portal"} or name.endswith((".service",".timer")):
                files[name] = data
        files["renderer"] = (build/"renderer").read_bytes()
        files["group.key"] = key.read_bytes()
        files["SHA256SUMS"] = "".join(f"{hashlib.sha256(data).hexdigest()}  {name}\n"
                                       for name,data in sorted(files.items())).encode()
    files.update({"Quelle/"+name:data for name,data in sources.items()})
    dest = out / f"Aquarium-{role.capitalize()}.zip"
    with ZipFile(dest,"w",compression=ZIP_DEFLATED) as z:
        for name,data in files.items():
            z.writestr(name,data)
    with ZipFile(dest) as z:
        assert z.testzip() is None
        if role != "vorschau":
            for entry in z.read("SHA256SUMS").decode().splitlines():
                digest,name = entry.split("  ")
                assert hashlib.sha256(z.read(name)).hexdigest()==digest
    print(dest.name, dest.stat().st_size)

card = build / "card"
if card.is_dir():
    dest = out / "Aquarium-SD-Windows.zip"
    with ZipFile(dest, "w", compression=ZIP_DEFLATED) as z:
        for name in ("Master.cmd", "Slave.cmd", "Liesmich.txt", "prepare.ps1",
                     "start.sh", "setup.sh", "aquawall-setup.service"):
            z.write(card/name, name)
        for name in ("Aquarium-Master.zip", "Aquarium-Slave.zip", "Anleitung-Panorama.md"):
            z.write(out/name, name)
    with ZipFile(dest) as z:
        if z.testzip() is not None:
            raise ValueError("Fehler im SD-Paket")
    print(dest.name, dest.stat().st_size)
