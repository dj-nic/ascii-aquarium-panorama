# Panorama 4.2.1

## Bestehende Geräte aktualisieren

Auf dem Windows-PC mit angemeldeter GitHub CLI `Pi-Connect-4.2.1.cmd` starten. Den kopierten Befehl gleich im Master-Terminal ausführen und den temporären Downloadlink privat halten. Installation und Dienstprüfung abwarten.

Bei Slaves ab 4.1 am Master `aqua update-all` starten. Den Fortschritt mit `journalctl -fu aqua-distribute` verfolgen. Bei Slaves vor 4.1 einmalig das entpackte Paket `Slave-4.2.1-SD.zip` und `Update.cmd` auf der vorhandenen bootfs-Karte verwenden. Ablauf wie in [4.1](Panorama41.md), das Verzeichnis heißt jetzt `aqua-v421`. Nach Abschluss `aqua versions` und `aqua status` prüfen.

## Tagesablauf

Die Einstellungen in `/etc/aquawall/settings.json` bestimmen alle Zeiten. Die Begrüßung erscheint in den ersten fünf Minuten der Öffnungszeit mit Wochentag, Datum, Uhr und Wetter für Oldenburg. Bei späterem Neustart wird sie nicht nachgeholt. Ohne Wetterdaten bleibt die Uhr sichtbar.

Beim Wechsel zum Flughafen sinkt die Wasserlinie in zehn Sekunden über die gesamte Reihe. Ab zwei Bildschirmen ziehen zusätzlich ein großer Wal im Aquarium und ein Jumbo im klassischen Lufthansa-Stil am Flughafen durch die Reihe. Die Wartezeit beträgt bei normaler Ereignisrate 20 bis 40 Minuten je Motiv. Die Windows-Vorschau enthält Direktansichten mit simulierten Daten.

Zwei Minuten vor Ende erscheint die Abschaltanzeige. Der nächste Start überspringt Samstag, Sonntag, Feiertage des eingestellten Bundeslands und Einträge aus `/etc/ascii-aquarium/ruhetage.txt`. Ein Feiertagsgruß hat Vorrang vor dem Wochenendgruß. Die TV-Schaltzeiten bleiben unverändert.

## Warnungen

Die Anzeige verwendet die [Warnungen des Deutschen Wetterdienstes](https://www.dwd.de/DWD/warnungen/warnapp/json/warnings.json) für [Stadt Oldenburg (Oldb), Warnzelle 103403000](https://www.dwd.de/DE/leistungen/opendata/help/warnungen/cap_warncellids_csv.csv?__blob=publicationFile). Die höchste aktive Stufe erscheint unten mit Ereignis und Gültigkeitsende. Der Master prüft bei jedem regulären Netzfenster und während der Anzeige bei LAN-Verbindung alle fünf Minuten. Es entstehen keine zusätzlichen WLAN-Fenster. Bei gesperrtem DWD-Zugriff können Warnungen fehlen. Abgelaufene Meldungen und Datenstände über einer Stunde werden ausgeblendet.

## Diagnose

`aqua status` fragt die bekannten Slaves über den authentifizierten Bluetooth-Updatekanal ab. Dafür kann sudo erforderlich sein. Geräte ab 4.2 melden CPU-Temperatur, gemessene Bildrate der Ausgabe und den Zustand des Bildstroms. RTT ist die gemessene Hin- und Rücklaufzeit beim Zeitabgleich. Der Prozentwert zeigt, wie viele der letzten maximal 200 Bilder später als die geplante Wiedergabezeit beim Slave eintrafen. Die Werte beschreiben die Übertragung und messen keine Funkfeldstärke. Fehlende Werte werden als zwei Striche angezeigt. Während eines Updates die Abfrage nach Abschluss wiederholen.
