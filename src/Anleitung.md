# ASCIIQuarium Panorama 4

## Vorschau auf Windows

Aquarium-Vorschau.zip entpacken und Vorschau.exe starten. Im Browser Anzahl der Bildschirme, Szene, Saison und Wetter ändern. Der Server lauscht nur auf dem eigenen PC. Das Konsolenfenster mit Strg+C schließen. Die Vorschau simuliert die Daten und verwendet dieselbe Bildberechnung wie der Pi. Schrift und Farben können am TV abweichen.

## Installation der Reihe

Für jeden Fernseher einen Pi 3B mit Raspberry Pi OS Lite Trixie 64 Bit, eigener Bluetooth-Adresse und eigener Stromversorgung verwenden. Der Pi muss auch bei ausgeschaltetem Fernseher Strom haben. Für die Installation zunächst das Einrichtungs-WLAN mit Internet benutzen. Bluetooth, NetworkManager und das normale KMS-Overlay müssen verfügbar sein. Keine manuelle Bluetooth-Kopplung nötig.

Die zusammengehörigen ZIPs privat aufbewahren. Beide enthalten denselben zufälligen Gruppenschlüssel. Der Master ist per Bluetooth sichtbar. Das Programm authentifiziert die Gegenstelle und prüft jedes Bild mit HMAC. Die Bildübertragung selbst ist unverschlüsselt. Das Slave-Paket ist für alle rechten Geräte identisch.

1. Aquarium-Master.zip auf den linken Pi kopieren, etwa mit `scp Aquarium-Master.zip benutzer@aquarium-master.local:~/` bei passender Adresse. Dort ausführen.

```bash
unzip Aquarium-Master.zip -d ~/panorama-master
cd ~/panorama-master
sudo bash install-master.sh
sudo reboot
```

2. Aquarium-Slave.zip auf jeden weiteren Pi kopieren und dort ausführen.

```bash
unzip Aquarium-Slave.zip -d ~/panorama-slave
cd ~/panorama-slave
sudo bash install-slave.sh
sudo reboot
```

3. Beim ersten Verbinden die Geräte von links nach rechts einzeln starten. Erst den nächsten einschalten, wenn der vorherige im Panorama erscheint. Bei gleichzeitigem Erststart entscheidet die Verbindungsreihenfolge. Später wird sie auf dem Master in `/var/lib/aquawall/row.json` gespeichert. Nach einem Verbindungsverlust bleibt der Platz 120 Sekunden reserviert. Danach rückt der Rest zusammen. Später zurückkehrende Geräte kommen ganz rechts hinzu. Ohne Master zeigt der Slave nach etwa drei Sekunden ein eigenes Aquarium. Eine bereits übermittelte Abschaltfrist läuft weiter.

Die Software unterstützt bis zu sieben Slaves. Wie viele gleichzeitig flüssig laufen, hängt von der Bluetooth-Verbindung und der Last auf dem Pi ab. Erst mit zwei Geräten testen. Der Master berechnet die gesamte Szene in Go und sendet komprimierte Ausschnitte mit Zeitstempel über Bluetooth Classic. Die Zielrate beträgt 20 Bilder pro Sekunde.

## Bild und TV

Der Pi gibt 1920 × 1080 bei 60 Hz aus. Die Konsole tty8 nutzt 160 × 45 Zeichen (150 %) oder 120 × 33 Zeichen (200 %). Am 4K-TV das Bild ohne Overscan auf die volle Fläche skalieren. Das entspricht bei 3840 × 2160 einer Verdopplung je Achse. Die Schrift kann je nach TV-Bildverarbeitung weicher aussehen. Die ersten Sicherungen von config.txt und cmdline.txt liegen neben den Originalen mit der Endung .vor-ascii-aquarium.

An jedem Samsung Anynet+ aktivieren. Sleep-Timer und automatische Abschaltung bei Inaktivität am TV deaktivieren. Die Helligkeit am Gerät einstellen und bei Bedarf den Energiesparmodus abschalten. Der Pi steuert die Panelhelligkeit nicht. CEC sendet Image View On und Active Source zum Start sowie Standby zum Ende. Um 12 Uhr und zusätzlich alle 2 Stunden 45 Minuten ab Boot wird bei bestätigtem Einschaltzustand einmal Leiser gedrückt und losgelassen. Das kann die Lautstärke schrittweise senken. Ob der TV dadurch seinen Abschalttimer zurücksetzt, hängt vom Modell ab.

## Betrieb und Daten

- Montag bis Freitag nach Berliner Zeit um 07:30 einschalten und um 16:00 ausschalten. Feiertage werden offline mit python3-holidays berechnet. Bei Neuinstallation gilt Niedersachsen. Bei einem Update den vorhandenen Wert in `/etc/ascii-aquarium/bundesland` prüfen und für Oldenburg auf NI setzen. Weitere freie Tage in `/etc/ascii-aquarium/ruhetage.txt` eintragen, jeweils ein Datum wie 2026-12-24 pro Zeile. Nach Änderungen neu starten.
- Ohne bestätigte Uhrzeit läuft das Aquarium ohne Uhr. Der Master weckt keinen Fernseher. Die zusätzliche Leiser-Taste funktioniert unabhängig von der Uhrzeit. Nach Zeitsynchronisation wird der aktuelle Sollzustand übernommen.
- Vormittags läuft das Aquarium mit 130 % Tempo. Von 12 bis 16 Uhr erscheint der Flughafen Frankfurt. Die Jahreszeiten wechseln am 1. März, Juni, September und Dezember. Die Winterdekoration bleibt bis Ende Februar. Auf jedem Bildschirm erscheinen 45 Sekunden Uhr und Datum, dann 15 Sekunden Wetter in zwei Ansichten, sofern eine passende Vorhersage vorliegt.
- Die Wetterdaten für Oldenburg kommen von [Open-Meteo](https://open-meteo.com/) unter [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Die Wettervorhersage wird für sieben Tage zwischengespeichert. Die Fluganimation ist simuliert und verwendet zeitweise aktuelle Kennungen aus der Umgebung von FRA von [adsb.lol](https://www.adsb.lol/) unter [ODbL](https://opendatacommons.org/licenses/odbl/1-0/). Sie ist keine verbindliche Flugauskunft. Vor öffentlichem oder gewerblichem Einsatz die Nutzungsbedingungen der Datenanbieter prüfen.

## Einmaliger Abschluss nach dem Test

**Dabei wird das aktuell verbundene Einrichtungs-WLAN samt gespeichertem Passwort entfernt. Eine WLAN-SSH-Verbindung bricht ab.** Vorher lokalen Zugang oder Ethernet sicherstellen. Der Abschluss bearbeitet passende NetworkManager-Profile und unterstützte cloud-init- und Netplan-Konfigurationen. Andere WLAN-Profile bleiben gespeichert, ihr automatisches Verbinden wird deaktiviert. Externe Sicherungen und Protokolle werden nicht bereinigt.

Auf jedem Gerät lokal mit Strg+Alt+F2 anmelden, ins jeweilige entpackte Verzeichnis wechseln und bei verbundenem Einrichtungs-WLAN ausführen.

```bash
sudo bash abschluss.sh
sudo reboot
```

Bis zum Abschluss bleibt bei Neuinstallationen das bisherige Netzwerk für Tests aktiv. Nach Abschluss bleibt das WLAN der Slaves aus. Der Master versucht beim Boot maximal zehn Minuten lang das offene WLAN **Telekom**. Bei Erfolg schaltet er WLAN früher ab. Er versucht den kostenlosen Zugang im erkannten Telekom-Portal per Chromium. Änderungen am Portal, Anmeldepflicht oder eine stark falsche Uhr können das verhindern. Die HTTPS-Prüfung bleibt aktiv.

An Arbeitstagen folgen kurze Fenster von höchstens etwa zwei Minuten für Wetter stündlich von 07:30 bis 15:30 und Flugdaten über WLAN halbstündlich und bei LAN jede Minute von 12:00 bis 15:30. Bei fehlender Uhrzeit erfolgt stündlich ein neuer Versuch. Bei dauerhaft fehlendem Zugang ist Ethernet für die Zeitsynchronisation eine Alternative.

## Diagnose

Mit Strg+Alt+F8 zurück zum Panorama. Auf beiden Geräten helfen diese Befehle.

```bash
systemctl status ascii-aquarium.service ascii-aquarium-guard.timer
journalctl -b -u ascii-aquarium.service -u ascii-aquarium-guard.service
sudo ascii-aquarium-tv status
sudo ascii-aquarium-tv sync --date 2026-12-25T10:00
```

Die Datumssimulation sendet keinen CEC-Befehl. Zum echten Test nacheinander `sudo ascii-aquarium-tv on`, `sudo ascii-aquarium-tv guard` und `sudo ascii-aquarium-tv off` verwenden. Am Master zusätzlich prüfen.

```bash
timedatectl
nmcli radio wifi
journalctl -b -u aquawall-online.service -u ascii-hotspot-portal.service
```

Der frühere Dienst ascii-hotspot.service wird ersetzt. Ohne Abschluss läuft der Portal-Dienst üblicherweise noch nicht. Bei Problemen nach dem Abschluss lokal per `sudo nmcli radio wifi on` und `sudo nmtui` wieder ein WLAN einrichten. Für eine längere Wartung vorher `sudo systemctl stop aquawall-online.service` auf dem Master ausführen.

## Quellcode

Im Ordner Quelle liegen Go-Renderer, Python-Steuerung, Dienste, Tests und Installationsskripte. Zum Neuaufbau unter Windows mit Go im Suchpfad build.ps1 in PowerShell starten. Anschließend unter Linux oder WSL im Quellordner `python3 package.py` ausführen. Für dieselbe Gerätegruppe vor dem Packen den bisherigen group.key im übergeordneten Ordner ablegen. Andernfalls entsteht ein neuer Schlüssel. Lizenz siehe COPYING.
