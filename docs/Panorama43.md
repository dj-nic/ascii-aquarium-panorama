# Panorama 4.3.3

Am Windows-PC mit angemeldeter GitHub CLI `Pi-Connect-4.3.3.cmd` starten und den kopierten Befehl gleich im Master-Terminal ausführen. Die gesamte Darstellung kommt vom Master. Für gleiche Programmstände danach bei Slaves ab 4.1 `aqua update-all` und nach Abschluss `aqua versions` verwenden. Für ältere Slaves gibt es `Slave-4.3.3-SD.zip` mit dem Verzeichnis `aqua-v433`. Siehe [Installationsablauf](Panorama42.md).

## Bildschirme

Beim Flughafen sind die Flugdaten auf dem ersten Bildschirm oben rechts und auf dem letzten oben links. Bei einem Bildschirm stehen sie rechts. Die Uhr und das Wetter bleiben an ihrer bisherigen Position. Im Winter steht der Weihnachtsgruß auf den äußeren Anzeigen mittig über beiden Szenen. Die Windows-Vorschau enthält ein simuliertes Eurowings-Beispiel.

## Flüge in Frankfurt

Der Master nutzt [adsb.lol](https://www.adsb.lol/) im Umkreis von 40 Seemeilen um FRA. Die Auswahl beschränkt sich auf hinterlegte Kennungen der Lufthansa Group einschließlich Eurowings. Die ASCII-Farben und Kürzel orientieren sich an der jeweiligen Marke. Wetlease, Codeshares, individuelle Bemalungen und Sonderlackierungen können abweichen.

Der Master fragt bei [adsbdb](https://www.adsbdb.com/) pro Aktualisierung bis zu sechs noch unbekannte öffentliche Flugkennungen ab. Zuordnungen bleiben eine Stunde, fehlende Treffer zehn Minuten im Speicher. Bei Verbindungsfehlern pausieren die Zusatzabfragen mindestens fünf Minuten. Der Firmenproxy muss HTTPS zu api.adsbdb.com erlauben, damit die Routen ergänzt werden. Es gibt keine zusätzlichen WLAN-Zeitfenster.

| Anzeige | Bedeutung |
| --- | --- |
| START oder LANDUNG | Zwei aufeinanderfolgende Meldungen derselben Maschine zeigen in Flughafennähe einen Wechsel zwischen Boden und Luft innerhalb von 150 Sekunden. |
| AN FRA oder AB FRA | Die zugeordnete Route endet oder beginnt in Frankfurt. Flugkennungen können wiederverwendet werden. |
| AN FRA? oder AB FRA? | Schätzung aus Flughöhe, Entfernung, Kurs und Vertikalgeschwindigkeit ohne passende Route. |
| FRA BODEN | Bodenmeldung in Flughafennähe. |
| REGION | Übrige Gruppenflüge einschließlich möglicher Überflüge, wenn keine gleich frischen lokalen Treffer vorliegen. |
| Archiv oder DEMO | Ältere Meldung bis 30 Minuten beziehungsweise simulierte Daten. |

Seit 4.3.3 verwenden Starts und Landungen dieselbe feste Flugkurve wie im Demo-Modus. Messwerte helfen bei der Zuordnung und stehen auf der Flugtafel. Regionale Überflüge bleiben auf einer festen Höhe, reine Bodenmeldungen auf der Rollbahn. Die 21 Sekunden pro Durchlauf sind eine Zeitrafferdarstellung. Flugbewegungen werden nicht mit einer offiziellen Ankunfts- oder Abflugliste abgeglichen. Der große Panorama-Jumbo bleibt ein eigenständiges Ereignis.

## Flugwiederholungen ab 4.3.1

Der Master zeigt jede ADS-B-Flugkennung einmal pro Besuch. Eine neue Positionsmeldung mit derselben Kennung setzt die Animation nicht erneut in Gang. Nach mehr als 30 Minuten ohne frische Meldung kann dieselbe Kennung wieder erscheinen. Der Speicher gilt je Raster und wird beim Neustart des Renderers geleert. Bei ausgeschöpfter Flugliste bleibt der Bodenverkehr aktiv. Die Flugtafeln warten auf den nächsten Flug. Der Demo-Modus bei fehlenden Daten und das separate Panorama-Ereignis bleiben erhalten.

Seit 4.3.2 zieht der kleine Hintergrundflieger mit Kondensstreifen in allen Flughafenphasen vorbei. Er ist rein dekorativ und hat keinen Einfluss auf die Flugtafel.
