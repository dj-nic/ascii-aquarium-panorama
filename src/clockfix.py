import http.client
import logging
import secrets
import time
from email.utils import parsedate_to_datetime
from pathlib import Path

NTP = Path("/run/systemd/timesync/synchronized")
HTTPS = Path("/run/aquawall-https-clock")
SOURCES = (("connectivitycheck.gstatic.com", "/generate_204"),
           ("www.cloudflare.com", "/cdn-cgi/trace"),
           ("www.microsoft.com", "/robots.txt"))


def ready():
    return NTP.exists() or HTTPS.exists()


def sample(host, path):
    conn = http.client.HTTPSConnection(host, timeout=5)
    try:
        start = time.monotonic()
        conn.request("GET", path + "?t=" + secrets.token_hex(8),
                     headers={"Cache-Control": "no-cache"})
        response = conn.getresponse()
        end = time.monotonic()
        if not 200 <= response.status < 400 or end-start > 6 or int(response.getheader("Age","0")) > 2:
            raise ValueError("Keine frische Antwort")
        date = parsedate_to_datetime(response.getheader("Date",""))
        if date.tzinfo is None or date.year < 2026:
            raise ValueError("Datum unplausibel")
        return date.timestamp()+0.5-(start+end)/2
    finally:
        conn.close()


def synchronize():
    offsets = []
    for host,path in SOURCES:
        if NTP.exists():
            return True
        try:
            offset = sample(host,path)
        except (OSError,ValueError,TypeError,OverflowError,http.client.HTTPException) as exc:
            logging.warning("Zeitquelle %s: %s",host,exc)
            continue
        for other in offsets:
            if abs(other-offset) <= 3:
                target = time.monotonic()+(other+offset)/2
                if not NTP.exists():
                    if not HTTPS.exists() or abs(target-time.time()) > 2:
                        time.clock_settime(time.CLOCK_REALTIME,target)
                    HTTPS.touch()
                    logging.info("Systemzeit per HTTPS bestaetigt")
                return True
        offsets.append(offset)
    return False
