#!/usr/bin/python3
"""BlueZ discovery, RFCOMM transport and local console for the Go renderer."""
import collections
import settings
import curses
import hashlib
import hmac
import json
import logging
import os
import queue
import secrets
import socket
import struct
import subprocess
import sys
import threading
import time
import zlib
from pathlib import Path

ROOT = Path("/opt/aquawall")
STATE = Path("/var/lib/aquawall")
RUN = Path("/run/aquawall")
SCALE=settings.OPTIONS["Scale"]
SIZE=14400 if SCALE==150 else 7920
CHANNEL = 21
HEADER = struct.Struct("!dBHH")
CLOCK = struct.Struct("!d")
DELAY = 0.18
MONO = time.monotonic
ERRORS = (OSError, ValueError, zlib.error, queue.Empty)


def atomic(path, content):
    tmp = path.with_suffix(".tmp")
    tmp.write_text(content)
    tmp.replace(path)


def daemon(fn, *args):
    threading.Thread(target=fn, args=args, daemon=True).start()


def latest(q, item):
    while True:
        try:
            q.put_nowait(item)
            return
        except queue.Full:
            try:
                q.get_nowait()
            except queue.Empty:
                pass


class Row:
    def __init__(self, path, now):
        self.lock = threading.Lock()
        self.path = path
        self.order = json.loads(path.read_text()) if path.exists() else []
        self.offline = dict.fromkeys(self.order, now)
        self.active = {}

    def expire(self, now):
        for addr, since in list(self.offline.items()):
            if now - since >= 120:
                self.order.remove(addr)
                del self.offline[addr]
                atomic(self.path, json.dumps(self.order))
                logging.info("Platz freigegeben %s", addr)

    def join(self, addr, now):
        with self.lock:
            self.expire(now)
            if addr in self.active:
                raise ValueError("Bereits verbunden")
            if addr not in self.order:
                if len(self.order) >= 7:
                    raise ValueError("Reihe voll")
                self.order.append(addr)
                atomic(self.path, json.dumps(self.order))
            self.offline.pop(addr, None)
            self.active[addr] = queue.Queue(1)
            logging.info("Position %s verbunden %s", self.order.index(addr)+1, addr)
            return self.active[addr]

    def leave(self, addr, now):
        with self.lock:
            del self.active[addr]
            self.offline[addr] = now

    def snapshot(self, now):
        with self.lock:
            self.expire(now)
            return [self.active.get(addr) for addr in self.order]


def read(sock, count):
    buf = bytearray()
    while len(buf) < count:
        block = sock.recv(count - len(buf))
        if not block:
            raise ConnectionError("Verbindung beendet")
        buf.extend(block)
    return bytes(buf)


def mac(key, data):
    return hmac.digest(key, data, "sha256")[:16]


def session(sock, key, server):
    nonce = secrets.token_bytes(32)
    sock.sendall(nonce)
    other = read(sock, 32)
    pair = nonce + other if server else other + nonce
    secret = hmac.digest(key, pair, "sha256")
    sock.sendall(mac(secret, b"M" if server else b"S"))
    if not hmac.compare_digest(read(sock, 16), mac(secret, b"S" if server else b"M")):
        raise ValueError("Falsche Gruppe")
    return secret


def adapter(master, alias):
    import dbus
    bus = dbus.SystemBus()
    root = bus.get_object("org.bluez", "/")
    objects = dbus.Interface(root, "org.freedesktop.DBus.ObjectManager")
    name = "org.bluez.Adapter1"
    path = next(p for p, obj in objects.GetManagedObjects().items() if name in obj)
    controller = bus.get_object("org.bluez", path)
    props = dbus.Interface(controller, "org.freedesktop.DBus.Properties")
    props.Set(name, "Powered", dbus.Boolean(True))
    if master:
        props.Set(name, "Alias", alias)
        props.Set(name, "DiscoverableTimeout", dbus.UInt32(0))
        props.Set(name, "Discoverable", dbus.Boolean(True))
        return
    discovery = dbus.Interface(controller, name)
    discovery.SetDiscoveryFilter({"Transport": dbus.String("bredr", variant_level=1)})
    discovery.StartDiscovery()
    try:
        for _ in range(16):
            time.sleep(1)
            for device in objects.GetManagedObjects().values():
                info = device.get("org.bluez.Device1", {})
                if info.get("Name") == alias:
                    return str(info["Address"])
    finally:
        discovery.StopDiscovery()


def radio():
    sock = socket.socket(socket.AF_BLUETOOTH, socket.SOCK_STREAM, socket.BTPROTO_RFCOMM)
    # Application pairing with challenge-response, no interactive BlueZ agent.
    sock.setsockopt(274, 4, bytes([1, 0]))
    return sock


def publish(sock, addr, key, row):
    with sock:
        try:
            sock.settimeout(4)
            secret = session(sock, key, True)
            output = row.join(addr, MONO())
            try:
                while True:
                    request=read(sock,1)
                    if request not in (b"T",b"N"):
                        raise ValueError("Protokoll")
                    output.scale=150 if request==b"N" else 200
                    clock = CLOCK.pack(MONO())
                    sock.sendall(clock + mac(secret, clock))
                    for _ in range(100):
                        stamp, action, remaining, frame = output.get(timeout=4)
                        packed = zlib.compress(frame, 2)
                        packet = HEADER.pack(stamp, action, remaining, len(packed)) + packed
                        sock.sendall(packet + mac(secret, packet))
            finally:
                row.leave(addr, MONO())
        except ERRORS as error:
            logging.warning("%s getrennt: %s", addr, error)


def serve(row, key, alias):
    while True:
        try:
            adapter(True, alias)
            with radio() as listener:
                listener.bind(("00:00:00:00:00:00", CHANNEL))
                listener.listen(7)
                listener.settimeout(30)
                while True:
                    try:
                        peer, (addr, _) = listener.accept()
                    except socket.timeout:
                        adapter(True, alias)
                        continue
                    daemon(publish, peer, addr, key, row)
        except Exception as error:
            logging.warning("Bluetooth-Master: %s", error)
            time.sleep(5)


# Sliding sample of delivery times relative to the synchronized presentation deadline.
delivery=collections.deque(maxlen=200)
rtt_ms=None
display_fps=None

def follow(sock, secret, inbox):
    global rtt_ms
    delivery.clear()
    samples = collections.deque(maxlen=10)
    while True:
        start = MONO()
        sock.sendall(b"N" if SCALE==150 else b"T")
        clock = read(sock, 8)
        end = MONO()
        if not hmac.compare_digest(mac(secret, clock), read(sock, 16)):
            raise ValueError("Zeitabgleich")
        rtt_ms=round((end-start)*1000,1)
        samples.append((end-start, (end+start)/2-CLOCK.unpack(clock)[0]))
        offset = min(samples)[1]
        for _ in range(100):
            head = read(sock, HEADER.size)
            stamp, action, remaining, size = HEADER.unpack(head)
            if not 0 < size <= SIZE+64 or action > 3:
                raise ValueError("Bildformat")
            payload = read(sock, size)
            if not hmac.compare_digest(mac(secret, head+payload), read(sock, 16)):
                raise ValueError("Signatur")
            decoder = zlib.decompressobj()
            frame = decoder.decompress(payload, SIZE+1)
            if not decoder.eof or len(frame) != SIZE or not abs(stamp+offset-MONO()) < 2:
                raise ValueError("Veraltetes oder defektes Bild")
            delivery.append(MONO()>stamp+offset+DELAY)
            latest(inbox, (stamp+offset, action, remaining, frame))


def connect(key, alias, inbox):
    saved = STATE/"master"
    addr = saved.read_text().strip() if saved.exists() else None
    attempts = 0
    while True:
        try:
            if not addr or attempts >= 4:
                addr = adapter(False, alias) or addr
                attempts = 0
            if addr:
                with radio() as sock:
                    sock.settimeout(6)
                    sock.connect((addr, CHANNEL))
                    secret = session(sock, key, False)
                    attempts = 0
                    atomic(saved, addr)
                    logging.info("Master verbunden %s", addr)
                    follow(sock, secret, inbox)
        except Exception as error:
            logging.warning("Master-Verbindung: %s", error)
            attempts += 1
        time.sleep(4)


def tile(data, count, index):
    cols=320 if len(data)==14400*count else 240
    stride = cols * count
    return b"".join(data[p:p+cols] for p in range(index*cols, len(data), stride))


def render(engine, count, config):
    engine.stdin.write(json.dumps(dict(config, Count=count)).encode()+b"\n")
    engine.stdin.flush()
    size=count*(14400 if config.get("Scale",150)==150 else 7920)
    data = engine.stdout.read(size)
    if len(data) != size:
        raise RuntimeError("Renderer beendet")
    return data


def controller(commands):
    previous = 0
    last_attempt = 0
    while True:
        action = commands.get()
        if not action or action == previous:
            continue
        if previous == 0 and MONO()-last_attempt < 30 and last_attempt:
            continue
        # 1 = standby, 2 = eingeschaltet, 3 = Mittag
        command = "off" if action == 1 else "on" if previous in (0, 1) else None
        try:
            if command:
                subprocess.run(["ascii-aquarium-tv", command], stdout=sys.stderr, check=True, timeout=90)
            if action == 3:
                subprocess.run(["ascii-aquarium-tv", "guard"], stdout=sys.stderr, check=True, timeout=25)
            previous = action
        except (OSError, subprocess.SubprocessError) as error:
            logging.warning("CEC: %s", error)
            previous = 0
            last_attempt = MONO()


def animate(master, row, incoming, frames, commands):
    config = {}
    action = 0
    if master:
        from schedule import Schedule
        schedule = Schedule()
    thermal=settings.Thermal()
    fps=20
    last_stats=MONO()
    counter=0
    with subprocess.Popen([ROOT/"renderer", "render"], stdin=-1, stdout=-1) as engine:
        next_frame = 0
        next_check = 0
        last_remote = -10
        deadline = None
        remaining = 0
        while True:
            if not master:
                if MONO()-last_stats>=3:
                    temp=settings.temperature()
                    fps=thermal.fps(temp,MONO())
                    last_stats=MONO()
                    samples=list(delivery)
                    atomic(Path("/run/aqua-stats"),json.dumps(dict(temperature=temp,target=fps,
                        connected=MONO()-last_remote<3,scale=SCALE,fps=display_fps,rtt=rtt_ms,
                        late=round(100*sum(samples)/len(samples),1) if samples else None)))
                if deadline and MONO() >= deadline:
                    latest(commands, 1)
                    deadline = None
                try:
                    wait = 0.05 if MONO()-last_remote < 3 else 0
                    stamp, action, remaining, frame = incoming.get(timeout=wait)
                    last_remote = MONO()
                    if action:
                        deadline = stamp+remaining if remaining else None
                    if action:
                        latest(commands, action)
                    if stamp>=next_frame-.005:
                        latest(frames, (stamp, frame))
                        next_frame=max(next_frame+1/fps,stamp)
                    continue
                except queue.Empty:
                    if MONO()-last_remote < 3:
                        continue
            if master and MONO() >= next_check:
                config, action = schedule.get()
                remaining = schedule.until_close(config,action)
                config["ClosingSeconds"] = remaining
                latest(commands, action)
                next_check = MONO()+0.5
            if master:
                config.update(settings.OPTIONS)
                config["Mode"]=settings.MODE.read_text().strip() if settings.MODE.exists() else "auto"
            outputs = row.snapshot(MONO()) if master else []
            count = 1+len(outputs)
            config["Scale"]=SCALE
            data = render(engine, count, config)
            grids={SCALE:data}
            targets=[getattr(q,"scale",None) for q in outputs]
            for scale in set(targets)-{None,SCALE}:
                grids[scale]=render(engine,count,dict(config,Scale=scale))
            stamp = MONO()
            local = tile(data, count, 0)
            if master and not config.get("Now"):
                try:
                    msg = (RUN/"status").read_text()
                except OSError:
                    msg = "Netzwerk startet"
                line = ("  Uhrzeit fehlt | " + msg)[:120].ljust(120)
                local = b"".join(bytes((ch,93)) for ch in line.encode("ascii","replace")) + local[240:]
            latest(frames, (stamp, local))
            for index, output in enumerate(outputs, 1):
                if output is not None and targets[index-1] is not None:
                    latest(output, (stamp, action, remaining, tile(grids[targets[index-1]], count, index)))
            counter+=1
            if master and stamp-last_stats>=3:
                temp=settings.temperature()
                fps=thermal.fps(temp,stamp)
                atomic(Path("/run/aqua-stats"),json.dumps(dict(temperature=temp,fps=round(counter/(stamp-last_stats),1),target=fps,slaves=sum(q is not None for q in outputs),slots=count,mode=config.get("Mode","auto"),scale=settings.OPTIONS["Scale"])))
                last_stats=stamp
                counter=0
            next_frame = max(next_frame+1/fps, stamp)
            time.sleep(max(0, next_frame-MONO()))


def display(screen, frames):
    global display_fps
    measured=None
    painted=0
    rows,cols=(45,160) if SCALE==150 else (33,120)
    size=rows*cols*2
    curses.curs_set(0)
    screen.leaveok(True)
    for i in range(1,8):
        curses.init_pair(i,i,0)
    previous = b""
    notify_at = 0
    was_active = False
    check = 0
    while True:
        stamp, frame = frames.get(timeout=15)
        now = MONO()
        if now >= check:
            check = now + .25
            try:
                active = Path("/sys/class/tty/tty0/active").read_text().strip()=="tty8"
            except OSError:
                active = True
            if active and not was_active:
                screen.clearok(True)
                previous = b""
            was_active = active
        if screen.getmaxyx() != (rows,cols):
            raise RuntimeError("Falsches Konsolenraster")
        for pos in range(0,size,2):
            if previous[pos:pos+2] == frame[pos:pos+2]:
                continue
            char, color = frame[pos:pos+2]
            attr = curses.color_pair(color%10) if color%10 in range(1,8) else 0
            if color == 90:
                attr = curses.A_DIM
            elif color >= 90:
                attr |= curses.A_BOLD
            y,x = divmod(pos//2,cols)
            draw = screen.insch if pos==size-2 else screen.addch
            draw(y,x,char if 32<=char<127 else 32,attr)
        time.sleep(max(0,stamp+DELAY-MONO()))
        screen.refresh()
        if measured is None:
            measured=now
        else:
            painted+=1
            if now-measured>=3:
                display_fps=round(painted/(now-measured),1)
                measured,painted=now,0
        if os.getenv("WATCHDOG_USEC") and now>=notify_at:
            with socket.socket(socket.AF_UNIX,socket.SOCK_DGRAM) as sock:
                sock.sendto(b"WATCHDOG=1",os.environ["NOTIFY_SOCKET"].replace("@",chr(0),1) if os.environ["NOTIFY_SOCKET"].startswith("@") else os.environ["NOTIFY_SOCKET"])
            notify_at=now+5
        previous = frame


if __name__ == "__main__":
    logging.basicConfig(level=logging.INFO)
    master = Path("/etc/aquawall/role").read_text().strip()=="master"
    key = Path("/etc/aquawall/key").read_bytes()
    alias = "Aquawall-"+hashlib.sha256(key).hexdigest()[:12]
    row = Row(STATE/"row.json", MONO())
    incoming = queue.Queue(5)
    frames = queue.Queue(6)
    commands = queue.Queue(1)
    if master:
        daemon(serve,row,key,alias)
    else:
        import btupdate
        daemon(connect,key,alias,incoming)
        daemon(btupdate.listen,key)
    daemon(controller,commands)
    daemon(animate,master,row,incoming,frames,commands)
    curses.wrapper(display,frames)
