#!/usr/bin/python3
import json
import unicodedata
from settings import OPEN,AIR,CLOSE
import logging
import time
import subprocess
from pathlib import Path
from datetime import datetime
import urllib.request
import urllib.error
from schedule import ZONE, STATE, SYNC, Schedule, weather, WARNINGS
from wall import atomic
from clockfix import ready, synchronize

FORECAST = ("https://api.open-meteo.com/v1/forecast?latitude=53.14&longitude=8.21"
            "&hourly=weather_code,temperature_2m,wind_speed_10m,precipitation_probability"
            "&daily=sunrise,sunset,temperature_2m_min,temperature_2m_max"
            "&timezone=Europe%2FBerlin&timeformat=unixtime&forecast_days=7")
FLIGHTS = "https://api.adsb.lol/v2/lat/50.0379/lon/8.5622/dist/40"
PROFILE = Path("/etc/ascii-hotspot/profile-uuid")

def status(message):
    atomic(Path("/run/aquawall/status"), message)
    logging.info("%s",message)


def nm(*args):
    subprocess.run(["nmcli","--wait","20",*args],check=True,timeout=24)


def fetch(url, path):
    with urllib.request.urlopen(url,timeout=9) as response:
        payload = response.read(4*1024*1024).decode()
    data = json.loads(payload)
    if url == FORECAST:
        weather(data,datetime.now(ZONE))
    elif not isinstance(data.get("ac"),list):
        raise ValueError("ADS-B-Format")
    if url == FLIGHTS:
        stamp=float(data.get("now",0))
        if stamp>1e11:
            stamp/=1000
        if not data["ac"] or abs(time.time()-stamp)>60:
            raise ValueError("Keine aktuelle Flugliste")
    atomic(path,payload)
    logging.info("Aktualisiert: %s",path.name)


DWD="https://www.dwd.de/DWD/warnungen/warnapp/json/warnings.json"

def parse_dwd(payload):
    prefix="warnWetter.loadWarnings("
    raw=payload.strip()
    if not raw.startswith(prefix) or not raw.endswith(");"):
        raise ValueError("DWD-Format")
    data=json.loads(raw[len(prefix):-2])
    items=[]
    for a in data["warnings"].get("103403000",[]):
        event=str(a["event"]).replace("\u00dc","UE").replace("\u00d6","OE").replace("\u00c4","AE")
        event=unicodedata.normalize("NFKD",event).encode("ascii","ignore").decode()
        event=" ".join(event.split())[:46]
        items.append(dict(start=int(a["start"]),end=int(a["end"]),level=int(a["level"]),event=event))
    return dict(time=int(data["time"]),items=items)

def refresh_warnings():
    try:
        with urllib.request.urlopen(DWD,timeout=8) as response:
            data=parse_dwd(response.read(8*1024*1024).decode())
        atomic(WARNINGS,json.dumps(data))
    except (OSError,ValueError,TypeError,KeyError,AttributeError,OverflowError) as error:
        logging.warning("DWD: %s",error)

flight_retry = 0
failures = 0

def refresh_flights():
    global flight_retry,failures
    if time.monotonic() < flight_retry:
        return
    try:
        fetch(FLIGHTS,Path("/run/aquawall/flights.json"))
    except (OSError,ValueError,TypeError) as error:
        failures = min(failures+1,5)
        wait = min(900,60*2**failures)
        if isinstance(error, urllib.error.HTTPError):
            retry = error.headers.get("Retry-After","")
            if retry.isdigit():
                wait=max(wait,int(retry))
        flight_retry=time.monotonic()+wait
        logging.warning("Flugdaten: %s, Pause %ss",error,wait)
    else:
        failures=0
        flight_retry=time.monotonic()+55


def cable():
    try:
        return Path("/sys/class/net/eth0/carrier").read_text().strip()=="1"
    except OSError:
        return False

def lan_online():
    try:
        if not cable():
            return False
        if urllib.request.getproxies().get("https"):
            # A corporate proxy may permit the data providers but block Google.
            for probe in ("https://connectivitycheck.gstatic.com/generate_204", FORECAST):
                try:
                    with urllib.request.urlopen(probe,timeout=5) as reply:
                        if reply.status==204 or (probe==FORECAST and reply.status==200 and "hourly" in json.load(reply)):
                            return True
                except (OSError,ValueError):
                    pass
        for url, expected in (
            ("https://connectivitycheck.gstatic.com/generate_204","204"),
            ("https://www.cloudflare.com/cdn-cgi/trace","200"),
            (FORECAST,"200"),
        ):
            result = subprocess.run(
                ["curl","--noproxy","*","--interface","eth0","--max-time","5",
                 "--silent","--output","/dev/null","--write-out","%{http_code}",url],
                capture_output=True,text=True,timeout=7)
            if result.returncode == 0 and result.stdout == expected:
                return True
    except (OSError,subprocess.TimeoutExpired) as exc:
        logging.warning("LAN-Pruefung: %s",exc)
    return False


def update(want_weather, want_flights, boot):
    managed = PROFILE.exists()
    if managed:
        nm("radio","wifi","off")
        status("Pruefe Internet ueber LAN")
        if boot:
            subprocess.run(["nm-online","-s","-q","-t","15"],timeout=18)
        if lan_online():
            status("LAN online | WLAN aus")
            managed = False
    window = max(0,600-int(time.monotonic())) if boot else 120
    if not managed:
        window = 120
    deadline = time.monotonic()+window
    if managed and window < 5:
        nm("radio","wifi","off")
        return
    try:
        if managed:
            subprocess.run(["systemd-run", "--quiet", "--collect", "--on-active="+str(window)+"s",
                            "--timer-property=AccuracySec=1s", "--unit=aquawall-cutoff",
                            "/usr/bin/nmcli","radio","wifi","off"],check=True,timeout=10)
            status("WLAN: Suche Telekom (2.4 GHz)")
            # Prefer the hotspot over a broken Ethernet gateway during fallback.
            nm("connection","modify","--temporary","uuid",PROFILE.read_text().strip(),
               "ipv4.route-metric","10","ipv4.dns-priority","-50")
            nm("radio","wifi","on")
            time.sleep(3)
            wifi_connected = False
            while True:
                try:
                    nm("connection","up","uuid",PROFILE.read_text().strip(),"ifname","wlan0")
                    wifi_connected = True
                    break
                except subprocess.SubprocessError:
                    if lan_online():
                        nm("radio","wifi","off")
                        status("LAN wieder online | WLAN aus")
                        break
                    status("WLAN: Telekom nicht verbunden | erneuter Versuch")
                    if time.monotonic()+28>=deadline:
                        raise
                    time.sleep(4)
            while time.monotonic()+12 < deadline and wifi_connected:
                status("WLAN verbunden | Portal wird geprueft")
                portal = subprocess.run(["systemctl","start","ascii-hotspot-portal.service"],timeout=98)
                status("Internet erreichbar | Warte auf NTP" if portal.returncode==0 else "WLAN verbunden | Portal/HTTPS nicht bestaetigt")
                if portal.returncode and lan_online():
                    nm("radio","wifi","off")
                    status("LAN wieder online | WLAN aus")
                    break
                if portal.returncode==0 or time.monotonic()+95>=deadline:
                    break
                time.sleep(5)
        if not ready():
            subprocess.run(["systemctl","restart","systemd-timesyncd.service"],timeout=12)
        until = min(deadline,time.monotonic()+15)
        while not ready() and time.monotonic()<until:
            time.sleep(1)
        while not SYNC.exists() and time.monotonic()+5 < deadline:
            status("NTP fehlt | Pruefe HTTPS-Zeit")
            if synchronize() or ready():
                break
            status("HTTPS-Zeit nicht bestaetigt | Warte auf NTP")
            for _ in range(25):
                if ready() or time.monotonic() >= deadline:
                    break
                time.sleep(1)
        if not ready():
            logging.warning("Zeit noch unbekannt")
            return
        now = datetime.now(ZONE)
        if want_weather:
            try:
                fetch(FORECAST,STATE/"weather.json")
            except (OSError,ValueError,TypeError,KeyError,IndexError) as error:
                logging.warning("Wetter: %s",error)
        if AIR<=now.hour*60+now.minute<CLOSE and (boot or want_flights) and Schedule().working(now):
            refresh_flights()
        refresh_warnings()
    finally:
        if managed:
            if not ready():
                p = Path("/run/aquawall/status")
                status((p.read_text() if p.exists() else "Netzfehler")[:66]+" | WLAN aus, neuer Versuch stuendlich")
            nm("radio","wifi","off")
            subprocess.run(["systemctl","stop","aquawall-cutoff.timer"],timeout=10,stderr=subprocess.DEVNULL)


def due(now, workday):
    if not workday or not OPEN<=now.hour*60+now.minute<CLOSE:
        return False,False
    return (now.minute==30,
            now.hour*60+now.minute>=AIR and (now.minute in (0,30) or now.hour*60+now.minute==AIR))


def run():
    schedule = Schedule()
    boot = True
    last = None
    retry = 0
    checked=None
    while True:
        now = datetime.now(ZONE)
        slot = now.strftime("%Y%m%d%H%M")
        forecast, flights = due(now,schedule.working(now))
        unknown = not ready()
        if (not boot and not unknown and checked!=slot and now.minute%5==0
                and not (forecast or flights) and OPEN<=now.hour*60+now.minute<CLOSE and schedule.working(now)):
            checked=slot
            if cable():
                refresh_warnings()
        # Additional LAN-only slots never activate the hotspot.
        if (not boot and not unknown and last!=slot and not flights
                and AIR<=now.hour*60+now.minute<CLOSE and schedule.working(now)):
            last=slot
            if time.monotonic()>=flight_retry and cable():
                refresh_flights()
        if boot or (unknown and time.monotonic()>=retry) or (
                not unknown and slot!=last and (forecast or flights)):
            last = slot
            retry = time.monotonic()+3600
            try:
                update(boot or forecast or unknown,flights or unknown,boot)
            except Exception as error:
                logging.warning("Netzfenster: %s",error)
            boot = False
        time.sleep(5)


if __name__=="__main__":
    logging.basicConfig(level=logging.INFO)
    run()
