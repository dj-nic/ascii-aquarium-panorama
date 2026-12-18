# Architektur und Tests

## Vom Bild zum Fernseher

1. [schedule.py](../src/schedule.py) ermittelt am Master anhand der bestätigten Systemzeit die Szene, den Betriebszustand und die Restzeit bis 16 Uhr. [online.py](../src/online.py) aktualisiert Wetter und Flugkennungen unabhängig von der Animation.
2. [wall.py](../src/wall.py) startet den Go-Renderer als lokalen Prozess. Pro Bild übergibt Python eine JSON-Zeile mit der Anzahl der Geräte, Zeit und Wetter. [main.go](../src/main.go) liefert je Zeichen zwei Bytes für Zeichen und Farbe. Die Zeilen umfassen die gesamte Reihe.
3. Der Master zerlegt das Bild in 160 × 45 oder 120 × 33 Zeichen je Fernseher. Über Bluetooth Classic auf RFCOMM-Kanal 21 bekommt jeder Slave seinen komprimierten Ausschnitt, einen Zeitstempel und den TV-Zustand. Die Zielrate liegt bei 20 Bildern pro Sekunde.
4. Die Geräte gleichen monotone Uhren ab und puffern die Anzeige um 180 ms. Jedes Gerät schreibt auf tty8 und bedient seinen eigenen CEC-Anschluss. Bei Ausfall des Masters erscheint nach etwa drei Sekunden ein lokales Aquarium. Eine bereits übermittelte Abschaltfrist läuft weiter.

## Prüfen

Unter Windows führt [build.ps1](../src/build.ps1) die Go-Tests aus. Unter Linux mit Go, Python 3, systemd und einer aktuellen Version von python3-holidays im Ordner `src` testen.

```bash
go test ./...
python3 test_wall.py -v
bash verify.sh
for file in *.sh ../card/*.sh; do bash -n "$file" || exit 1; done
```

Die Tests prüfen Szenen und Wetterwechsel, Ablauf der Flugkennungen, Feiertage, Zeitfenster, Bildaufteilung, Platzreservierung und den authentifizierten Datenstrom über ein lokales Socketpaar. Die systemd-Prüfung verwendet vorübergehende ausführbare Dateien. Sie installiert keine Dienste.

## Abnahme vor Ort

| Versuch | Erwartung |
| --- | --- |
| Erststart mit LAN und ohne Telekom-WLAN | Auf bootfs endet aquarium-setup.log mit FERTIG und der Rolle. Der Pi startet neu. |
| Standortwechsel ohne LAN | Master versucht die Portalverbindung. Uhr und Wetter nach erfolgreicher Synchronisation prüfen. |
| Zwei Displays nebeneinander | Ein Motiv bewegt sich über die Bildgrenze. Keine Bootmeldungen auf tty8. |
| Mittleren Slave kurz trennen | Die Position bleibt 120 Sekunden reserviert. Bei längerer Trennung schrumpft die Reihe. |
| TV über `ascii-aquarium-tv` testen | Einschalten, Eingangswahl, Lautstärketaste und Standby einzeln am jeweiligen Gerät prüfen. |
| Ganzer Arbeitstag | Start um 07:30, Szenenwechsel um 12:00 und Standby um 16:00 einschließlich TV-Inaktivitätstimer beobachten. |

Die [Betriebsanleitung](../src/Anleitung.md) enthält die passenden Diagnosebefehle.
