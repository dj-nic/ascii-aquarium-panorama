from settings import OPEN, AIR, CLOSE
import json
import logging
from datetime import datetime, date
from zoneinfo import ZoneInfo
from pathlib import Path
import holidays
from clockfix import ready

ZONE = ZoneInfo("Europe/Berlin")
STATE = Path("/var/lib/aquawall")
CONFIG = Path("/etc/ascii-aquarium")
SYNC = Path("/run/systemd/timesync/synchronized")


def weather(data, now):
    hourly, daily = data["hourly"], data["daily"]
    hour = int(now.timestamp())//3600*3600
    day = int(now.replace(hour=0,minute=0,second=0,microsecond=0,fold=0).timestamp())
    i = hourly["time"].index(hour)
    d = daily["time"].index(day)
    return dict(Valid=True,Code=int(hourly["weather_code"][i]),
                Temp=float(hourly["temperature_2m"][i]),Wind=float(hourly["wind_speed_10m"][i]),
                Rain=float(hourly["precipitation_probability"][i]),
                Min=float(daily["temperature_2m_min"][d]),Max=float(daily["temperature_2m_max"][d]),
                Sunrise=int(daily["sunrise"][d]),Sunset=int(daily["sunset"][d]))


class Schedule:
    def __init__(self):
        region = (CONFIG/"bundesland").read_text().strip()
        self.days = holidays.country_holidays("DE",subdiv=region)
        self.closed = set()
        for row in (CONFIG/"ruhetage.txt").read_text().splitlines():
            value = row.split("#")[0].strip()
            if value:
                self.closed.add(date.fromisoformat(value))
        self.version = None
        self.sky = {}

    def working(self, now):
        day = now.date()
        return day.weekday()<5 and day not in self.days and day not in self.closed

    def action(self, now):
        minute = now.hour*60 + now.minute
        if not self.working(now) or not OPEN<=minute<CLOSE:
            return 1
        return 3 if minute==AIR else 2

    @staticmethod
    def until_close(config,action):
        if action not in (2,3):
            return 0
        now = datetime.fromtimestamp(config["Now"],ZONE)
        return int((now.replace(hour=CLOSE//60,minute=CLOSE%60,second=0)-now).total_seconds())

    def get(self):
        if not (SYNC.exists() or ready()):
            return {},0
        now = datetime.now(ZONE)
        path = STATE/"weather.json"
        if path.exists():
            version = (path.stat().st_mtime_ns,int(now.timestamp())//3600)
            if version != self.version:
                self.version = version
                try:
                    self.sky = weather(json.loads(path.read_text()),now)
                except (KeyError,TypeError,IndexError,ValueError,OSError) as exc:
                    logging.warning("Keine passende Wetterstunde: %s",exc)
                    self.sky = {}
        return {"Now":int(now.timestamp()),"Weather":self.sky},self.action(now)
