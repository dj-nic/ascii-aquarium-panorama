import json
from pathlib import Path
from datetime import datetime

FILE=Path("/etc/aquawall/settings.json")
MODE=Path("/run/aqua-mode")
def read():
    d=json.loads(FILE.read_text()) if FILE.exists() else {}
    def minute(key,default):
        t=datetime.strptime(d.get(key,default),"%H:%M")
        return t.hour*60+t.minute
    start,airport,end=minute("open","07:30"),minute("airport","12:00"),minute("close","16:00")
    if not start<airport<end:
        raise ValueError("open < airport < close")
    speed,fish,events,scale=float(d.get("speed",1.3)),int(d.get("fish",0)),float(d.get("events",1)),int(d.get("scale",150))
    if not (.25<=speed<=3 and 0<=fish<=16 and .1<=events<=10 and scale in (150,200)):
        raise ValueError("speed, fish, events oder scale ausserhalb des Bereichs")
    return start,airport,end,dict(Speed=speed,Fish=fish,Events=events,Scale=scale,AirportStart=airport,Close=end)
OPEN,AIR,CLOSE,OPTIONS=read()

def temperature():
    try:
        return int(Path("/sys/class/thermal/thermal_zone0/temp").read_text())/1000
    except (OSError,ValueError):
        return None

class Thermal:
    level=0
    since=None
    def fps(self,temp,now):
        limits=(70,75,80)
        if temp is None:
            return 12
        level=sum(temp>=v for v in limits)
        if level>=self.level:
            self.level=level
            self.since=None
        elif temp<=limits[self.level-1]-3:
            if self.since is None:
                self.since=now
            elif now-self.since>=30:
                self.level-=1
                self.since=None
        else:
            self.since=None
        return (20,16,12,8)[self.level]

if __name__=="__main__":
    import subprocess
    font="24x12" if OPTIONS["Scale"]==150 else "32x16"
    subprocess.run(["/usr/bin/setfont","-C","/dev/tty8","/usr/share/consolefonts/Lat15-Terminus"+font+".psf.gz"],check=True)
