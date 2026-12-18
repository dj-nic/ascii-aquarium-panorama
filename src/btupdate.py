"""Versioned, signed updates over a second RFCOMM connection."""
import fcntl
import hashlib
import hmac
import json
import logging
from pathlib import Path
import re
import socket
import struct
import subprocess
import tarfile
import tempfile
import time

VERSION = "4.3.1"
ROOT = Path("/opt/aquawall")
STATE = Path("/var/lib/aquawall")
CACHE = STATE/"release"
PORT = 22
BLOCK = 8192
LIMIT = 16*1024*1024
PUBLIC = ROOT/"release.pub"


def number(value):
    if not isinstance(value,str) or not re.fullmatch(r"[0-9]{1,5}\.[0-9]{1,5}\.[0-9]{1,5}",value):
        raise ValueError("Versionsformat")
    return tuple(map(int,value.split(".")))


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def verify(folder):
    subprocess.run(["openssl","pkeyutl","-verify","-rawin","-pubin","-inkey",str(PUBLIC),
                    "-in",str(folder/"manifest"),"-sigfile",str(folder/"signature")],
                   check=True,capture_output=True,timeout=10)
    m=json.loads((folder/"manifest").read_bytes())
    number(m["version"])
    if (m["product"]!="aquawall-arm64" or type(m["size"]) is not int or
            not 0<m["size"]<=LIMIT or not re.fullmatch("[a-f0-9]{64}",m["sha256"])):
        raise ValueError("Manifest")
    return m


class Stream:
    def __init__(self,sock,key,server):
        import wall
        self.sock=sock
        sock.settimeout(20)
        self.secret=wall.session(sock,hmac.digest(key,b"aquawall-release-1","sha256"),server)
        self.seq=0

    def sign(self,b):
        self.seq+=1
        return hmac.digest(self.secret,struct.pack("!I",self.seq)+b,"sha256")

    def send(self,b):
        self.sock.sendall(struct.pack("!I",len(b))+b+self.sign(b))

    def recv(self):
        from wall import read
        n=struct.unpack("!I",read(self.sock,4))[0]
        if n>BLOCK: raise ValueError("Block zu gross")
        b=read(self.sock,n)
        if not hmac.compare_digest(self.sign(b),read(self.sock,32)):
            raise ValueError("Blocksignatur")
        return b


def receive(stream):
    stream.send(VERSION.encode())
    request=stream.recv()
    if request==b"metrics":
        stats=Path("/run/aqua-stats")
        try:
            values=json.loads(stats.read_text())
            values["age"]=round(time.time()-stats.stat().st_mtime)
        except (OSError,ValueError):
            values={}
        stream.send(json.dumps(values).encode())
        return
    if request!=b"offer":
        return
    folder=STATE/"incoming"
    folder.mkdir(mode=0o700,exist_ok=True)
    (folder/"manifest").write_bytes(stream.recv())
    (folder/"signature").write_bytes(stream.recv())
    m=verify(folder)
    if number(m["version"])<=number(VERSION):
        raise ValueError("Kein Upgrade")
    marker=folder/"identity"
    part=folder/"part"
    if not marker.exists() or marker.read_text()!=m["sha256"]:
        part.unlink(missing_ok=True)
        marker.write_text(m["sha256"])
    with part.open("ab") as f:
        offset=f.tell()
        stream.send(str(offset).encode())
        while offset<m["size"]:
            b=stream.recv()
            if len(b)!=min(BLOCK,m["size"]-offset):
                raise ValueError("Blocklaenge")
            f.write(b)
            offset+=len(b)
            stream.send(b"ok")
    if digest(part)!=m["sha256"]:
        part.unlink()
        raise ValueError("Pruefsumme")
    # Remove leftovers only after a previous installer has exited.
    if subprocess.run(["systemctl","is-active","--quiet","aqua-bt-install.service"]).returncode==0:
        raise RuntimeError("Installation läuft bereits")
    import shutil
    for old in folder.glob("stage-*"):
        if old.is_dir() and not old.is_symlink():
            shutil.rmtree(old)
    stage=Path(tempfile.mkdtemp(dir=folder,prefix="stage-"))
    try:
        with tarfile.open(part,"r:xz") as tar:
            tar.extractall(stage,filter="data")
        stream.send(b"verified")
        # A separate service survives restart of the display process.
        subprocess.run(["systemd-run","--unit=aqua-bt-install","--collect","--wait",
                        "/bin/bash",str(stage/"install-v4.sh")],check=True)
    finally:
        shutil.rmtree(stage,ignore_errors=True)


def listen(key):
    from wall import radio
    while True:
        try:
            with radio() as s:
                s.bind(("00:00:00:00:00:00",PORT))
                s.listen(1)
                while True:
                    peer,(addr,_)=s.accept()
                    with peer:
                        try:
                            if (STATE/"master").read_text().strip()==addr:
                                receive(Stream(peer,key,True))
                        except Exception as exc:
                            logging.warning("Bluetooth-Update: %s",exc)
        except OSError as exc:
            logging.warning("Updatekanal: %s",exc)
            time.sleep(10)


def send(stream,progress):
    version=stream.recv().decode()
    if number(version)>=number(VERSION):
        stream.send(b"status")
        return version
    m=verify(CACHE)
    data=CACHE/"payload.tar.xz"
    if m["version"]!=VERSION or digest(data)!=m["sha256"]:
        raise ValueError("Lokales Paket ungueltig")
    stream.send(b"offer")
    for f in ("manifest","signature"):
        stream.send((CACHE/f).read_bytes())
    offset=int(stream.recv())
    if not 0<=offset<=m["size"]: raise ValueError("Offset")
    with data.open("rb") as f:
        f.seek(offset)
        last=-1
        while b:=f.read(BLOCK):
            stream.send(b)
            if stream.recv()!=b"ok": raise ValueError("Bestaetigung")
            step=f.tell()*10//m["size"]
            if step!=last:
                progress(step*10)
                last=step
            time.sleep(.04)
    if stream.recv()!=b"verified": raise ValueError("Keine Freigabe")
    return None


def format_metrics(values):
    def metric(name,unit):
        x=values.get(name)
        return f"{x:g} {unit}" if type(x) in (float,int) else "--"
    link="Bildstrom getrennt"
    if type(values.get("age")) not in (float,int) or not 0<=values["age"]<=10:
        return "keine aktuelle Messung"
    if values.get("connected"):
        link=f"Bluetooth RTT {metric('rtt','ms')} | verspaetet {metric('late','%')}"
    return f"{metric('temperature','C')} | {metric('fps','FPS')} | {link} | vor {metric('age','s')}"

def update_all(status_only=False,metrics=False):
    from wall import radio
    if Path("/etc/aquawall/role").read_text().strip()!="master":
        raise SystemExit("Nur auf dem Master")
    key=Path("/etc/aquawall/key").read_bytes()
    lock=open("/run/aqua-distribution.lock","w")
    try:
        fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
    except BlockingIOError:
        print("Bluetooth-Update oder Abfrage aktiv. Bitte spaeter erneut versuchen.")
        return
    row=STATE/"row.json"
    peers=json.loads(row.read_text()) if row.exists() else []
    print("Master",VERSION,"Slaves",len(peers),flush=True)
    for i,addr in enumerate(peers,1):
        def contact(query):
            with radio() as sock:
                sock.settimeout(6)
                sock.connect((addr,PORT))
                stream=Stream(sock,key,False)
                if query:
                    v=stream.recv().decode()
                    number(v)
                    if metrics and number(v)>=(4,2,0):
                        stream.send(b"metrics")
                        data=json.loads(stream.recv())
                        if not isinstance(data,dict): raise ValueError("Messdaten")
                        return v+" | "+format_metrics(data)
                    stream.send(b"status")
                    return v+" | Messwerte ab 4.2" if metrics else v
                return send(stream,lambda pct:print("Slave",i,str(pct)+"%",flush=True))
        try:
            v=contact(True)
            print("Slave",i,v,flush=True)
            if status_only or number(v)>=number(VERSION): continue
            for attempt in range(3):
                try:
                    contact(False)
                    break
                except OSError:
                    if attempt==2: raise
                    time.sleep(5)
            # Do not advance to the next device before the startup health check.
            time.sleep(32)
            for attempt in range(8):
                try:
                    v=contact(True)
                    if v==VERSION: break
                except OSError:
                    pass
                time.sleep(5)
            else:
                raise RuntimeError("Start nicht bestaetigt, Reihe angehalten")
            print("Slave",i,v,"OK",flush=True)
        except (OSError,ValueError) as exc:
            print("Slave",i,"nicht erreichbar oder noch ohne SD-Update",exc,flush=True)
            if not status_only: raise

if __name__=="__main__":
    update_all()
