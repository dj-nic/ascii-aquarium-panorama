"""Build the master-only payload, offline kit and Pi Connect fallback."""
import base64,json,subprocess
import hashlib
import io
import tarfile
import zipfile
from pathlib import Path

here = Path(__file__).resolve().parent
repo = here.parent
out = repo / "outputs"
out.mkdir(exist_ok=True)
payload = out / "master.tar.xz"
files = {name:(repo/"src"/name).read_bytes() for name in (
    "btupdate.py","release.pub","settings.py","settings.json","aqua","online.py", "schedule.py", "wall.py", "clockfix.py", "ascii-hotspot-portal",
    "ascii-aquarium.service", "aquawall-online.service", "COPYING")}
files["renderer"] = (repo/"renderer").read_bytes()
files["install-v4.sh"] = (here/"install-v4.sh").read_bytes()
digest = lambda data: hashlib.sha256(data).hexdigest()
files["SHA256SUMS"] = "".join(f"{digest(data)}  {name}\n" for name,data in files.items()).encode()
def archive(target):
    with tarfile.open(target,"w:xz") as tar:
        for name,data in files.items():
            info = tarfile.TarInfo(name)
            info.mode = 0o755 if name=="renderer" else 0o644
            info.size = len(data)
            tar.addfile(info,io.BytesIO(data))
inner=out/"payload.tar.xz"
archive(inner)
files["payload.tar.xz"]=inner.read_bytes()
files["manifest"]=json.dumps(dict(product="aquawall-arm64",version="4.1.1",size=inner.stat().st_size,sha256=digest(files["payload.tar.xz"])),sort_keys=True).encode()
(out/"manifest").write_bytes(files["manifest"])
key=Path.home()/".local/share/aquawall/release.pem"
subprocess.run(["openssl","pkeyutl","-sign","-rawin","-inkey",str(key),"-in",str(out/"manifest"),"-out",str(out/"signature")],check=True)
subprocess.run(["openssl","pkeyutl","-verify","-rawin","-pubin","-inkey",str(repo/"src/release.pub"),"-in",str(out/"manifest"),"-sigfile",str(out/"signature")],check=True)
files["signature"]=(out/"signature").read_bytes()
archive(payload)
data = payload.read_bytes()
sha = digest(data)
with zipfile.ZipFile(out/"Slave-4.1.1-SD.zip","w",zipfile.ZIP_DEFLATED) as z:
    z.write(payload,payload.name)
    z.writestr("SHA256SUMS",sha+"  master.tar.xz\n")
    z.writestr("update.sh",(here/"update.sh").read_text().replace("DIGEST",sha))
    for f in ("Update.ps1","Update.cmd"):
        z.write(here/f,f)

# The download and hash check run as the signed-in user before sudo.
end = "echo '"+sha+"  master.tar.xz' | sha256sum -c - && tar -xJf master.tar.xz && sudo systemd-run --collect --wait --unit=aqua-v4-install /bin/bash \"$PWD/install-v4.sh\""
cmd = """(set -e; cd "$(mktemp -d)"; curl -fSL --max-time 180 --retry 2 --proto '=https' -o master.tar.xz 'DOWNLOAD_URL'; """+end+")"
(out/"Befehl.ps1").write_text((here/"Link.ps1").read_text().replace("COMMAND",cmd.replace("'","''")),encoding="utf-8-sig")
encoded = base64.b64encode(data).decode()
with zipfile.ZipFile(out/"Master-4.1.1-Text.zip","w",zipfile.ZIP_DEFLATED) as z:
    z.writestr("000.txt",'mkdir -p -m700 ~/aqua-'+sha[:12]+' && cd ~/aqua-'+sha[:12]+'\n')
    for n,i in enumerate(range(0,len(encoded),48000),1):
        block = encoded[i:i+48000]
        lines = "\n".join(block[j:j+1000] for j in range(0,len(block),1000))
        z.writestr(f"{n:03}.txt",f"base64 -d > part{n:03} <<'END'\n{lines}\nEND\n")
    z.writestr("999.txt","cat part??? > master.tar.xz && "+end+"\n")
print(sha, len(data), n)

with zipfile.ZipFile(out/"Pi-Connect-4.1.1.zip","w",zipfile.ZIP_DEFLATED) as z:
    z.write(out/"Befehl.ps1","Befehl.ps1")
    z.writestr("Pi-Connect.cmd",'@echo off\r\npowershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0Befehl.ps1"\r\npause\r\n')

command=base64.b64encode((out/"Befehl.ps1").read_text(encoding="utf-8-sig").encode("utf-16le")).decode()
assert len(command)<7800
(out/"Pi-Connect-4.1.1.cmd").write_bytes(("@echo off\r\npowershell.exe -NoProfile -EncodedCommand "+command+"\r\nif errorlevel 1 echo GitHub-Anmeldung pruefen.\r\npause\r\n").encode())
