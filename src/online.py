#!/usr/bin/python3
import json
import logging
import time
import subprocess
from pathlib import Path
from datetime import datetime
import urllib.request
from schedule import ZONE, STATE, SYNC, Schedule, weather
from wall import atomic

FORECAST = ("https://api.open-meteo.com/v1/forecast?latitude=53.14&longitude=8.21"
            "&hourly=weather_code,temperature_2m,wind_speed_10m,precipitation_probability"
            "&daily=sunrise,sunset,temperature_2m_min,temperature_2m_max"
            "&timezone=Europe%2FBerlin&timeformat=unixtime&forecast_days=7")
FLIGHTS = "https://api.adsb.lol/v2/lat/50.0379/lon/8.5622/dist/25"
PROFILE = Path("/etc/ascii-hotspot/profile-uuid")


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
    atomic(path,payload)
    logging.info("Aktualisiert: %s",path.name)


def update(want_weather, want_flights, boot):
    managed = PROFILE.exists()
    window = max(0,600-int(time.monotonic())) if boot else 120
    deadline = time.monotonic()+window
    if managed and window < 5:
        nm("radio","wifi","off")
        return
    try:
        if managed:
            subprocess.run(["systemd-run", "--quiet", "--collect", "--on-active="+str(window)+"s",
                            "--timer-property=AccuracySec=1s", "--unit=aquawall-cutoff",
                            "/usr/bin/nmcli","radio","wifi","off"],check=True,timeout=10)
            nm("radio","wifi","on")
            while True:
                try:
                    nm("connection","up","uuid",PROFILE.read_text().strip(),"ifname","wlan0")
                    break
                except subprocess.SubprocessError:
                    if time.monotonic()+28>=deadline:
                        raise
                    time.sleep(4)
            while time.monotonic()+12 < deadline:
                portal = subprocess.run(["systemctl","start","ascii-hotspot-portal.service"],timeout=98)
                if portal.returncode==0 or time.monotonic()+95>=deadline:
                    break
                time.sleep(5)
        if not SYNC.exists():
            subprocess.run(["systemctl","restart","systemd-timesyncd.service"],timeout=12)
        while not SYNC.exists() and time.monotonic()<deadline:
            time.sleep(1)
        if not SYNC.exists():
            logging.warning("Zeit noch unbekannt")
            return
        now = datetime.now(ZONE)
        if want_weather:
            try:
                fetch(FORECAST,STATE/"weather.json")
            except (OSError,ValueError,TypeError,KeyError,IndexError) as error:
                logging.warning("Wetter: %s",error)
        if 12<=now.hour<16 and (boot or want_flights) and Schedule().working(now):
            fetch(FLIGHTS,Path("/run/aquawall/flights.json"))
    finally:
        if managed:
            nm("radio","wifi","off")
            subprocess.run(["systemctl","stop","aquawall-cutoff.timer"],timeout=10,stderr=subprocess.DEVNULL)


def due(now, workday):
    if not workday or not 450<=now.hour*60+now.minute<960:
        return False,False
    return (now.minute==30,
            now.hour>=12 and now.minute in (0,30))


def run():
    schedule = Schedule()
    boot = True
    last = None
    retry = 0
    while True:
        now = datetime.now(ZONE)
        slot = now.strftime("%Y%m%d%H%M")
        forecast, flights = due(now,schedule.working(now))
        unknown = not SYNC.exists()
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
