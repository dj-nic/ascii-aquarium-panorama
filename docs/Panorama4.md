# Panorama 4 im Betrieb

## Versionswechsel

Auf dem Windows-PC mit angemeldeter GitHub CLI das Paket Pi-Connect-V4.zip entpacken und Pi-Connect.cmd starten. Den kopierten Befehl gleich im Pi-Connect-Terminal ausführen. Er enthält eine zeitlich begrenzte URL zum schlüsselfreien Paket. Den Link privat halten. Bei einem blockierten Download siehe [SD- und Textverfahren](Update.md). Das Update erkennt die installierte Rolle selbst. Bei der SD-Variante nur eine vorbereitete Karte mit abgeschlossener Erstinstallation einlegen.

Das Master-Update reicht für die Animationen der ganzen Reihe. Die Schrift ist eine lokale Konsoleneinstellung. Auf jedem aktualisierten Pi ist 150 % voreingestellt. Ältere Slaves verwenden weiter 200 %. Das Bluetooth-Bild bleibt bei 120 × 33 Zeichen. Der lokale Detailrenderer erweitert es auf 160 × 45, ergänzt Konturen und hält Wörter zusammen. Große Motive behalten annähernd ihre Fläche. Es entstehen keine zusätzlichen unabhängigen Positionen in der übertragenen Szene. Die HDMI-Ausgabe bleibt Full HD. Die Windows-Vorschau ermöglicht einen direkten Vergleich.

## Terminal

| Befehl | Wirkung |
| --- | --- |
| `aqua status` | Rolle, Messalter, Temperatur, Bildrate, Verbindungen und Datenalter auf dem jeweiligen Gerät |
| `aqua diagnose` | Ergänzt TV-Status und lokale Dienstprotokolle |
| `aqua weather` | Gespeicherte Prognose für die aktuelle Stunde |
| `aqua aquarium`, `aqua airport` | Anzeige am Master bis zum Neustart überschreiben. Der TV-Zeitplan läuft weiter. |
| `aqua auto` | Tagesplan wieder aktivieren |
| `aqua scale 200`, `aqua scale 150` | Schrift lokal ändern und Dienste neu starten |
| `aqua restart` | Konfiguration prüfen und Dienste neu laden |
| `aqua update` | Verfügbare Version mit angemeldeter GitHub CLI prüfen |
| `aqua update --install` | Neuere Version mit Prüfsumme installieren. Für das private Repository ohne GitHub CLI auf dem Pi stattdessen den Windows-Weg nutzen. |
| `aqua rollback` | Letzte gesicherte Programmversion des lokalen Geräts wiederherstellen |

Das Kommandozeilenprogramm wird erst mit Version 4 installiert. Für Änderungen fragt sudo bei Bedarf nach dem Passwort. Ein Neustart des Onlinedienstes kann eine reine WLAN-Verbindung unterbrechen. Ein Neustart der Anzeige kann außerhalb der Öffnungszeiten erneut Standby auslösen.

## Einstellungen

Auf dem Master `sudo nano /etc/aquawall/settings.json` verwenden. Danach `aqua restart`. Die Vorgaben stehen in [settings.json](../src/settings.json). Alle Uhrzeiten sind Berliner Ortszeit am selben Tag, in der Reihenfolge open, airport, close. speed ist der Faktor für das Aquarium (0,25 bis 3), fish die Anzahl normaler Einzelfische je Bildschirm (0 automatisch oder 1 bis 16), events der Zeitfaktor für seltene Ereignisse (0,1 bis 10). JSON verwendet den Dezimalpunkt. Die Winterüberflüge folgen dem Aquariumtempo. Bei 1,3 starten sie ungefähr alle 28 Sekunden. Jeder fünfte Flug ist ein Frachtflug. Die Geschenke bleiben nach dem Aufsetzen gut sechs Sekunden.

Der Zielwert fällt bei 70, 75 und 80 °C von 20 auf 16, 12 und 8 FPS. Aufstieg um eine Stufe nach 30 Sekunden mindestens drei Grad unter der jeweiligen Grenze. Bei fehlendem Sensor gelten 12 FPS. Die CPU-Frequenzverwaltung bleibt dem Betriebssystem überlassen. Die Slaves können höchstens die Bildrate des Masters erreichen.

Der Watchdog erwartet regelmäßige erfolgreiche Bildausgaben und startet den Dienst nach 30 Sekunden ohne Lebenszeichen neu. Bluetooth-Verbindungen werden erneut aufgebaut. Uhr und Flugtafel wandern alle 90 Sekunden leicht. Der siebentägige Wettercache bleibt über Neustarts erhalten. Nur zeitlich passende Stunden werden angezeigt.

## Motive

Fischschwarm, Hai, Schatztruhe, U-Boot, Quallen, Taucher, Krake, Schildkröte, Wrack und Strömung ergänzen das Aquarium. Wal und Schatzfund erscheinen im Aquarium, UFO, Ballon und Luftschiff auch am Flughafen. Rund um Ostern, Halloween und Neujahr gibt es weitere Motive. Zeiten für seltene Ereignisse zählen ab Programmstart. Ein Szenenwechsel kann ein Ereignis überspringen.

Sonderlackierungen, Durchstarten, Beleuchtung und Wettereffekte sind simuliert. Die Nachtansicht lässt sich nach Sonnenuntergang über die Szenenauswahl oder jederzeit in der Windows-Vorschau testen. Wettereffekte richten sich nach der Vorhersage für Oldenburg. Der Farbwechsel verwendet die gemeldeten Sonnenaufgangs- und Untergangszeiten.
