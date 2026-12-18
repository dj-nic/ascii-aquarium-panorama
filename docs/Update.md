# Panorama 4 auf einem bestehenden Master

Bestehende Slaves können weiterlaufen. Für die kleinere Schrift und lokale Temperaturregelung jeden Slave ebenfalls aktualisieren. Die Anzeige nutzt weiterhin RFCOMM-Kanal 21 und 160 × 45 Zeichen (150 %) oder 120 × 33 Zeichen (200 %) je Gerät. Während des Neustarts des Masterdienstes können die Slaves kurz ein lokales Aquarium anzeigen. Der Master behält den Bluetooth-Schlüssel, die Positionen, die Wetterkoordinaten, die HDMI-Konfiguration und den Feiertagskalender.

## Pi Connect

Auf einem Windows-PC mit angemeldeter GitHub CLI das lokal erzeugte Skript `outputs/Befehl.ps1` ausführen. Es fordert einen temporären Downloadlink für das private Release v4.0.0 an und kopiert den Installationsbefehl in die Zwischenablage. Den Befehl gleich im Master-Terminal einfügen. Den temporären Link privat halten. Bei Ablauf das Skript erneut starten. Der GitHub-Zugang bleibt auf dem PC.

Der Download läuft über HTTPS und berücksichtigt die Proxyvariablen der Shell. Erst nach erfolgreichem Download und SHA-256-Prüfung benötigt die Installation sudo. Der Dienst läuft unabhängig von der Sitzung. Nach etwa 22 Sekunden prüft er die Dienste und den Renderer. Bei einem Fehler während der Aktivierung werden die gesicherten Dateien aus dem ausgegebenen Verzeichnis unter /var/backups zurückkopiert. Das Backup bei Bedarf aufbewahren. Bei Verbindungsabbruch mit `journalctl -u aqua-v4-install -b` nachsehen.

## Wenn GitHub gesperrt ist

- Am einfachsten ist das SD-Paket. Den Master herunterfahren, die Karte einlegen, das entpackte Update.cmd starten, sicher auswerfen und wieder starten. Zwei Bootvorgänge abwarten. Protokoll auf bootfs unter aqua-v4/update.log. Bei einem abgebrochenen ersten Start kann aqua-v4/cmdline.original als cmdline.txt zurückkopiert werden.
- Ohne physischen Zugriff das Text-ZIP entpacken. In derselben Pi-Connect-Shell 000.txt, alle nummerierten Blöcke in Reihenfolge und zuletzt 999.txt einfügen. Jeden Block vollständig ausführen lassen. Nach einem Verbindungsabbruch zuerst wieder 000.txt ausführen. Fehlerhafte Blöcke lassen sich erneut einfügen. 999.txt prüft das komplette Archiv vor der Installation.

## Netz und Anzeige

Bei gestecktem LAN versucht der Master in den Betriebszeiten des Flughafens jede Minute die Flug-API zu erreichen. Bei Fehlern folgen Pausen von zwei bis 15 Minuten, gegebenenfalls länger nach Retry-After. Zusätzliche Abfragen wecken kein WLAN. Das WLAN behält die bisherigen halbstündlichen Fenster. Für einen expliziten Firmenproxy kann der Administrator /etc/aquawall/proxy.env mit HTTPS_PROXY und HTTP_PROXY im systemd-EnvironmentFile-Format anlegen, Dateirechte 0600 setzen und aquawall-online neu starten. Die HTTPS-Ersatzuhr verwendet direkte Verbindungen. Bei gesperrten Zeitquellen wird weiterhin eine funktionierende NTP-Verbindung benötigt.

Die Flugtafel bevorzugt frische Lufthansa- und Cargo-Meldungen vor anderen Fluggesellschaften im Radius von 40 Seemeilen um FRA. Nach zwei Minuten erscheint die Kennzeichnung Archiv, ab 30 Minuten wird keine neue Bewegung mit dieser Meldung begonnen. Eine laufende Animation bleibt 21 Sekunden stabil. Flugbewegungen sind Illustrationen. Alle sechs Minuten wechselt die Kulisse.

Die Uhr steht links auf dem ersten und rechts auf dem letzten Bildschirm, dazwischen mittig. Fische werden in drei Ebenen gezeichnet. CEC-Ausgaben gehen ins Journal. tty8 wird nach Rückkehr und alle fünf Sekunden vollständig neu gezeichnet.

## Pakete erstellen

Nach dem normalen Build im Repo-Stamm `python3 deploy/prepare.py` ausführen. Das Master-Archiv enthält weder Gruppenschlüssel noch Benutzerprofile. Nur das geprüfte Master-Archiv zum passenden privaten Release hochladen. Für spätere Versionen zuerst Release-Tag und SD-Verzeichnis ändern. Die vollständigen Erstinstallationspakete enthalten private Schlüssel und bleiben lokal.
