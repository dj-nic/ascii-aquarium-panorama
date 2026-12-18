#!/usr/bin/python3
import json
import unicodedata
import re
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


GROUP=set("DLH GEC EWG EWL SWR AUA BEL OCN CLH LHX DLA EDW ITY".split())
routes={}
previous={}
route_retry=0

def lookup_route(call):
    url="https://api.adsbdb.com/v0/callsign/"+call
    with urllib.request.urlopen(url,timeout=2) as response:
        entry=json.loads(response.read(65536))["response"]["flightroute"]
    if (entry.get("callsign_icao") or entry.get("callsign"))!=call:
        return ""
    def code(stop):
        return stop.get("iata_code") or stop.get("icao_code") or ""
    pair=[code(entry[key]) for key in ("origin","destination")]
    if all(re.fullmatch("[A-Z]{3,4}",v) for v in pair) and pair[0]!=pair[1]:
        return ">".join("FRA" if v=="EDDF" else v for v in pair)
    return ""

def enrich(data,stamp):
    global previous,route_retry
    now=time.monotonic()
    for key in list(routes):
        if routes[key][0]<=now:
            del routes[key]
    current={}
    candidates=[]
    for a in data["ac"]:
        if not isinstance(a,dict): continue
        call=str(a.get("flight","")).strip()
        if call[:3] not in GROUP or not re.fullmatch("[A-Z]{3}[0-9][A-Z0-9]{0,4}",call):
            continue
        a.pop("route",None)
        a.pop("observed",None)
        if not isinstance(a.get("seen_pos"),(float,int)) or not 0<=a["seen_pos"]<=60:
            continue
        key=(call,str(a.get("hex","")))
        dist=a.get("dst")
        alt=a.get("alt_baro")
        if isinstance(dist,(int,float)) and (alt=="ground" or isinstance(alt,(int,float))):
            sample=stamp-a["seen_pos"]
            current[key]=(sample,dist,alt)
            if key[1] and key in previous:
                last,d,h=previous[key]
                if 0<sample-last<=150:
                    if h=="ground" and d<=2.5 and dist<10 and alt!="ground" and 400<alt<6000:
                        a["observed"]="START"
                    if alt=="ground" and dist<=2.5 and d<10 and h!="ground" and 400<h<6000:
                        a["observed"]="LANDUNG"
            candidates.append((0 if "observed" in a else 1 if alt!="ground" and alt<12000 else 2 if alt=="ground" else 3,dist,call))
    previous=current
    # Limit optional requests even with an empty cache or a blocked proxy.
    budget=6
    for _,_,call in sorted(candidates):
        if call in routes:
            continue
        if not budget or time.monotonic()<route_retry:
            break
        budget-=1
        try:
            route=lookup_route(call)
        except urllib.error.HTTPError as error:
            if error.code==404:
                route=""
            else:
                wait=error.headers.get("Retry-After","") if error.headers else ""
                route_retry=now+max(300,int(wait) if wait.isdigit() else 300)
                logging.warning("Routen: HTTP %s",error.code)
                break
        except (OSError,ValueError,TypeError,KeyError,AttributeError) as error:
            route_retry=now+300
            logging.warning("Routen: %s",error)
            break
        routes[call]=(now+(3600 if route else 600),route)
    for a in data["ac"]:
        if not isinstance(a,dict): continue
        call=str(a.get("flight","")).strip()
        if call in routes and routes[call][1]:
            a["route"]=routes[call][1]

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
        enrich(data,stamp)
        payload=json.dumps(data,separators=(",",":"))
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
