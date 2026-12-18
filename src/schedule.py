from settings import OPEN, AIR, CLOSE
import json
import logging
from datetime import datetime, date, timedelta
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



WARNINGS = Path("/run/aquawall/dwd.json")
WEEK = ("Montag","Dienstag","Mittwoch","Donnerstag","Freitag","Samstag","Sonntag")

def warning(now):
    try:
        feed=json.loads(WARNINGS.read_text())
        stamp=int(now.timestamp()*1000)
        if not -60000 <= stamp-feed["time"] <= 3600000:
            return {}
        live=[a for a in feed["items"] if a["start"]<=stamp<a["end"] and 1<=a["level"]<=4]
        if live:
            a=max(live,key=lambda a:a["level"])
            end=datetime.fromtimestamp(a["end"]/1000,ZONE)
            return dict(Level=a["level"],Event=a["event"],Until=end.strftime("%d.%m. %H:%M"))
    except (OSError,ValueError,TypeError,KeyError,OverflowError):
        pass
    return {}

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
        day = now.date() if isinstance(now,datetime) else now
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

    def panels(self,now,action):
        if action not in (2,3):
            return {}
        left=self.until_close({"Now":int(now.timestamp())},action)
        panels=dict(Warning=warning(now),Morning=0 <= (now.hour*60+now.minute)-OPEN < 5)
        if 0<left<=120:
            day=now.date()+timedelta(days=1)
            holidays_ahead=[]
            while not self.working(day):
                if day in self.days:
                    holidays_ahead.append(day)
                day+=timedelta(days=1)
            greeting="Schoenen Feierabend!"
            if now.weekday()==4 or (day-now.date()).days>5-now.weekday():
                greeting="Schoenes Wochenende!"
            if holidays_ahead:
                holiday=holidays_ahead[0]
                greeting="Schoene Feiertage!" if len(holidays_ahead)>1 else "Schoenen Feiertag!"
                if holiday.month==12 and holiday.day in (25,26):
                    greeting="Frohe Weihnachten!"
                elif holiday.month==1 and holiday.day==1:
                    greeting="Guten Rutsch ins neue Jahr!"
                elif any("Oster" in self.days[d] or "Karfreitag" in self.days[d] for d in holidays_ahead):
                    greeting="Frohe Ostern!"
            panels.update(Farewell=greeting,NextOpen=f"{WEEK[day.weekday()]}, {day:%d.%m.%Y} um {OPEN//60:02}:{OPEN%60:02} Uhr")
        return panels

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
        action=self.action(now)
        return {"Now":int(now.timestamp()),"Weather":self.sky,**self.panels(now,action)},action
