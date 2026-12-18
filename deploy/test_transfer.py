"""Socket-pair exercise using the signed package; systemd is never started."""
import importlib.util
import socket
import sys
import tempfile
import threading
from pathlib import Path
from unittest.mock import patch

repo=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(repo/"src"))
import btupdate as sender
spec=importlib.util.spec_from_file_location("receiver",repo/"src/btupdate.py")
receiver=importlib.util.module_from_spec(spec)
spec.loader.exec_module(receiver)
receiver.VERSION="4.0.9"
receiver.PUBLIC=sender.PUBLIC=repo/"src/release.pub"
sender.CACHE=repo/"outputs"
key=b"test-group"
with tempfile.TemporaryDirectory() as tmp:
    receiver.STATE=Path(tmp)
    part=receiver.STATE/"incoming/part"
    original=sender.subprocess.run
    installs=[]
    def mockrun(args,**kw):
        if args[0]=="systemctl": return sender.subprocess.CompletedProcess(args,3)
        if args[0]=="systemd-run":
            assert Path(args[-1]).read_bytes()==(repo/"deploy/install-v4.sh").read_bytes()
            installs.append(1)
            return
        return original(args,**kw)
    def transfer(interrupt):
        a,b=socket.socketpair()
        errors=[]
        def consume():
            with b:
                try:
                    receiver.receive(receiver.Stream(b,key,True))
                except Exception as exc:
                    errors.append(exc)
        worker=threading.Thread(target=consume)
        worker.start()
        with a:
            def progress(n):
                if interrupt and n>=10:
                    raise InterruptedError()
            try:
                sender.send(sender.Stream(a,key,False),progress)
            except InterruptedError:
                assert interrupt
        worker.join(timeout=10)
        assert not worker.is_alive()
        if not interrupt:assert not errors,errors
    with patch.object(sender.subprocess,"run",mockrun),patch.object(sender.time,"sleep",lambda t:None):
        transfer(True)
        assert 0<part.stat().st_size<(sender.CACHE/"payload.tar.xz").stat().st_size and not installs
        transfer(False)
        assert installs==[1] and sender.digest(part)==sender.digest(sender.CACHE/"payload.tar.xz")
        (part.parent/"manifest").write_bytes(b"{}")
        try:
            receiver.verify(part.parent)
        except sender.subprocess.CalledProcessError:
            print("Resume, signed package and rejection of altered manifest OK")
        else:
            raise AssertionError("Tampered manifest accepted")
