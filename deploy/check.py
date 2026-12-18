"""Linux smoke test. Never touches the host's systemd or installed files."""
import os
import subprocess
import tempfile
import tarfile
import sys
import zipfile
import base64
from pathlib import Path

out = Path(__file__).resolve().parents[1]/"outputs"
with zipfile.ZipFile(out/"Master-4.3.2-Text.zip") as z:
    reconstructed = b"".join(base64.b64decode(b"".join(z.read(n).splitlines()[1:-1])) for n in sorted(z.namelist())[1:-1])
    assert reconstructed == (out/"master.tar.xz").read_bytes()
for role,failure in [("master",False),("master",True),("slave",False)]:
    with tempfile.TemporaryDirectory() as tmp:
        root=Path(tmp)
        stage=root/"stage"
        with tarfile.open(out/"master.tar.xz") as tar:
            tar.extractall(stage,filter="data")
        script=(stage/"install-v4.sh").read_text()
        for folder in ("/usr/local/bin","/opt/aquawall","/etc/systemd/system","/etc/aquawall","/usr/local/libexec","/var/backups","/var/lib/aquawall","/run"):
            (root/folder[1:]).mkdir(parents=True,exist_ok=True)
            script=script.replace(folder,tmp+folder)
        for f in ("renderer","wall.py","online.py","schedule.py"):
            (root/"opt/aquawall"/f).write_text("previous")
        (root/"etc/aquawall/role").write_text(role)
        script=script.replace("./renderer render",sys.argv[1]+" ./renderer render")
        preamble="""
uname(){ echo aarch64; }
systemctl(){ case "$*" in *MainPID*) echo 17;; *NRestarts*) echo 0;; esac; return 0; }
sleep(){ :; }
pgrep(){ return %d; }
""" % int(failure)
        result=subprocess.run(["bash","-c",preamble+script],cwd=stage)
        if not failure:
            restore=root/"var/backups/aquawall-last/restore.sh"
            subprocess.run(["bash","-n",restore],check=True)
            subprocess.run(["bash","-c",preamble+"\nsource "+str(restore)],check=True)
            assert (root/"opt/aquawall/renderer").read_bytes()==b"previous"
        assert result.returncode==int(failure)
        assert (root/"opt/aquawall/renderer").read_bytes()==b"previous"
        print("Rollback" if failure else "Upgrade","OK")
