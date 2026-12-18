# Panorama 4.1.1 installieren

Seit 4.1.1 ist die Uhr oben fünf Zeilen hoch. In den letzten 15 Sekunden vor dem geplanten Standby zeigt jeder Bildschirm eine eigene große Uhr mit Grund und Countdown. Die Uhrzeit richtet sich nach dem Tagesplan des Masters. Bei abgeschaltetem TV-Programm an Feiertagen und Ruhetagen entfällt der Countdown.

1. **Master zuerst.** Auf dem Windows-PC mit angemeldeter GitHub CLI `Pi-Connect-4.1.1.cmd` starten. Den kopierten Befehl gleich im Pi-Connect-Terminal des Masters einfügen. Der temporäre Link gewährt Zugriff auf das Paket. Privat halten und bei Ablauf die CMD erneut starten. Der Pi braucht HTTPS-Zugriff auf release-assets.githubusercontent.com. Bei gesperrtem Download siehe [Textverfahren](Update.md).
2. **Nur Slaves vor 4.1 einmal nachrüsten.** Den Pi herunterfahren, die vorhandene Karte am Windows-PC einlegen, `Slave-4.1.1-SD.zip` entpacken und `Update.cmd` starten. Nur eine Karte mit dem Namen bootfs anschließen. Das Programm prüft das Protokoll der Erstinstallation. Karte sicher auswerfen, wieder einsetzen und beide Bootvorgänge abwarten. Kein Neuformatieren und kein Internet am Slave erforderlich. Protokoll unter `aqua-v411/update.log`. Falls der erste Start vor der Wiederherstellung abbricht, `aqua-v411/cmdline.original` als `cmdline.txt` auf bootfs zurückkopieren.
3. **Ab Slave-Version 4.1** auf dem aktualisierten Master `aqua update-all` ausführen. Die neue Uhr ist bereits mit dem Master-Update sichtbar.
4. **Prüfen.** Auf dem Master `aqua versions` ausführen. Jeder erreichbare Slave sollte 4.1.1 melden. Bei 150 % nutzt jeder Bildschirm direkt 160 × 45 Zeichen. Alte Slaves bekommen während des Umstiegs eine eigene Szene mit 120 × 33 Zeichen. Übergänge können deshalb bis zum Abschluss versetzt sein. Für durchgängige Bilder überall dieselbe Skalierung verwenden.

## Spätere Updates

Zuerst ein neueres signiertes Paket auf dem Master installieren. Dann dort `aqua update-all` ausführen. Der Master aktualisiert ältere Slaves einzeln und wartet auf die Bestätigung der neuen Version. Bei Fehlern das Protokoll mit `journalctl -u aqua-distribute -b` prüfen, die Verbindung wiederherstellen und den Befehl erneut ausführen. Bereits aktuelle Geräte werden übersprungen. Die Übertragung kann nach einer Unterbrechung fortgesetzt werden.

Das Bild läuft über Bluetooth-Kanal 21, Updates über Kanal 22. Die Geräte authentifizieren sich mit dem Gruppenschlüssel. Der Slave prüft Version, Ed25519-Signatur und SHA-256. Der private Signaturschlüssel bleibt auf dem Build-Rechner unter `~/.local/share/aquawall/release.pem`. Separat sicher sichern. Ein Schlüsselwechsel erfordert einen vertrauenswürdigen Übergang für die bereits installierten Geräte.

## Bildkontrolle

Beim Test über mehrere Bildschirmgrenzen auf gleichbleibende Körperformen achten. Die Anzeige aktualisiert nur geänderte Zeichen. Nach Rückkehr zu tty8 wird die ganze Szene wiederhergestellt. Die fünfsekündliche Meldung an die Dienstüberwachung verändert das Bild nicht.
