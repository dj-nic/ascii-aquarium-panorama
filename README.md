# ASCII Aquarium Panorama 4.3

[Version 4.3 installieren und FRA-Flugdaten lesen](docs/Panorama43.md)

[Version 4.2 installieren, Tagesablauf, DWD und Slave-Diagnose](docs/Panorama42.md)

[4.1 installieren und per Bluetooth aktualisieren](docs/Panorama41.md)

[Version 4 · Befehle, Temperaturregelung und Skalierung](docs/Panorama4.md)

[Master über Pi Connect oder Textdateien aktualisieren](docs/Update.md)

Eine durchgehende ASCII-Szene für einen oder mehrere Fernseher. Ein Raspberry Pi links berechnet das ganze Bild. Weitere Pis zeigen über Bluetooth jeweils den nächsten Ausschnitt. So schwimmt ein Fisch am rechten Rand aus einem Fernseher und links in den nächsten hinein.

![Winteraquarium auf zwei Bildschirmen in der Windows-Vorschau](docs/tank.png)

## Tagesablauf

| Berliner Zeit | Anzeige und TV-Steuerung |
| --- | --- |
| 07:30 | HDMI-CEC weckt die Fernseher. Das Aquarium läuft mit 130 % Tempo. |
| 07:30 bis 07:35 | Begrüßung mit Datum, Uhr und Tageswetter. |
| 12:00 | Die Szene wechselt zum Flughafen Frankfurt. Der Pi sendet bei bestätigtem Einschaltzustand einmal „Leiser“. |
| 15:58 | Abschaltanzeige mit nächstem Betriebsbeginn. |
| 16:00 | Die Fernseher erhalten ein Standby-Signal. |

Der Zeitplan gilt montags bis freitags außer an Feiertagen in Niedersachsen und zusätzlich eingetragenen Ruhetagen. Ohne bestätigte Uhrzeit läuft das Aquarium ohne Uhr und ohne automatisches Aufwecken. Bei verfügbaren Wetterdaten wechselt die Anzeige rechts jede Minute für 15 Sekunden zur Vorhersage. Die Dekoration wechselt mit der Jahreszeit.

![Flughafen auf drei Bildschirmen mit simulierten Daten](docs/ap.png)

## Schnellstart unter Windows

Du brauchst Git, Go ab der Version in [go.mod](src/go.mod), Python 3.11 oder neuer und PowerShell. Der Build benötigt keine GitHub-Zugangsdaten oder API-Schlüssel. In PowerShell im Stammverzeichnis ausführen.

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\src\build.ps1
py -3 .\src\package.py
```

Der erste Befehl testet den Go-Code und erstellt die Windows-Vorschau und den Linux-Renderer für ARM64. Der zweite packt die Dateien. Bei Python unter WSL stattdessen `python3 src/package.py` aus dem Projektordner verwenden.

| Datei im Ordner `outputs/` | Verwendung |
| --- | --- |
| Aquarium-Vorschau.zip | Entpacken, Vorschau.exe öffnen und ein bis acht Bildschirme simulieren |
| Aquarium-SD-Windows.zip | Windows-Werkzeug für frische SD-Karten mit beiden Rollen |
| Aquarium-Master.zip | Manuelle Installation auf dem linken Pi |
| Aquarium-Slave.zip | Manuelle Installation auf allen weiteren Pis |

**Die drei Installationspakete enthalten den gemeinsamen Schlüssel.** Beim ersten Packen entsteht `group.key` im Projektordner. Sicher aufbewahren und für spätere Erweiterungen derselben Reihe wiederverwenden. Für eine unabhängige Reihe in einem neuen Checkout bauen. Keine Installationspakete als öffentliche Releases hochladen.

## SD-Karten ohne SSH vorbereiten

1. Pro Fernseher einen Raspberry Pi 3B mit eigener Stromversorgung und HDMI vorsehen. Raspberry Pi OS Lite 64 Bit Trixie mit [cloud-init](https://www.raspberrypi.com/news/cloud-init-on-raspberry-pi-os/) auf eine frische Karte schreiben. Eigene Hostnamen und Zugangsdaten wählen. WLAN im Imager auslassen.
2. **Vor dem ersten Start** die Karte wieder in Windows einlegen. Das fertige SD-ZIP vollständig auf dem PC entpacken. Im entpackten Ordner für den linken Pi `Master.cmd`, für alle anderen `Slave.cmd` starten. Den Laufwerksbuchstaben von `bootfs` eingeben.
3. Jeden Pi erstmals mit LAN und Internet starten. Die Einrichtung lädt Pakete und startet automatisch neu. Danach kann das LAN-Kabel abgezogen werden. Das WLAN „Telekom“ muss bei der Installation nicht in Reichweite sein. Der WLAN-Abschluss erfolgt bei dieser Methode automatisch.
4. Am Einsatzort erst den Master und dann jeden Slave einzeln von links nach rechts verbinden. Entscheidend ist die Reihenfolge der ersten Verbindung. Der Master hält frei gewordene Plätze zwei Minuten offen. Später zurückkehrende Geräte kommen ans rechte Ende.

Die [SD-Anleitung](card/Liesmich.txt) erklärt die Fehlerdiagnose beim ersten Start. Die [Betriebsanleitung](src/Anleitung.md) beschreibt den alternativen manuellen Installationsweg, Samsung Anynet+, zusätzliche Ruhetage, Netzfenster und CEC-Tests.

## Konfiguration und Grenzen

- Der Pi gibt 1080p mit 160 × 45 Zeichen (150 %) oder 120 × 33 Zeichen (200 %) aus. Ein 4K-TV skaliert das Signal. Helligkeit und automatische Abschaltung direkt am Fernseher einstellen.
- Standardstandort ist Oldenburg. Für einen anderen Ort die Koordinaten in [online.py](src/online.py), die Beschriftung in [scene.go](src/scene.go) und die Erwartung in [scene_test.go](src/scene_test.go) gemeinsam ändern und neu bauen. Das Bundesland steht auf dem Pi in `/etc/ascii-aquarium/bundesland`.
- Die Windows-Bilder zeigen eine Simulation. Der Code unterstützt bis zu sieben Slaves. Wie viele gleichzeitig flüssig laufen, muss am Aufbau getestet werden. Die Einrichtung am echten Pi, Funkstrecke, Samsung-CEC und Portal erfordern einen Test vor Ort.

## Entwicklung und Quellen

[Architektur und Tests](docs/Entwicklung.md) · [Umgang mit Schlüsseln](SECURITY.md) · [Lizenztext](LICENSE)

Die Fischanimation basiert auf **Asciiquarium** von Kirk Baucom mit ASCII-Grafiken von Joan Stark und Claudio Matsuoka. Die Hinweise zur GPL-2.0-or-later stehen in [aquarium.go](src/aquarium.go). Die Flughafenszene kombiniert die Go-Vorlagen `lufthansa.go` und `lufthansa_xmas.go`. Dieses Projekt ist unabhängig von den genannten Unternehmen.

Wettervorhersagen von [Open-Meteo](https://open-meteo.com/) unter [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Flugkennungen von [adsb.lol](https://www.adsb.lol/) unter [ODbL](https://opendatacommons.org/licenses/odbl/1-0/). Die Flugbewegungen sind simuliert. Vor einer Weiterveröffentlichung die Rechte an den beigesteuerten Vorlagen und die Nutzungsbedingungen der Datenanbieter prüfen.
