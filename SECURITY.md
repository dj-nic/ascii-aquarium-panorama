# Schlüssel und vertrauliche Daten

Das Repository enthält den Quellcode. Die installierbaren ZIPs enthalten einen zufälligen 32-Byte-Schlüssel. Wer ihn besitzt, kann gegenüber der Reihe als Gruppenmitglied auftreten. Das schließt die Übermittlung von TV-Steuerbefehlen ein.

- Quellcode und private Gerätepakete getrennt halten. Für Änderungen einen sauberen Checkout verwenden. Das Packskript nimmt auch zusätzliche Quelldateien aus `src/` auf.
- `group.key`, Gerätepakete, SD-Abbilder, cloud-init-Dateien, WLAN-Profile und Protokolle nicht in Issues, Commits oder Releases aufnehmen. Auch die Bootpartition und die Sicherung von `user-data` können vertrauliche Daten enthalten.
- Bei Schlüsselverlust oder Offenlegung eine neue Gruppe in einem frischen Checkout bauen und alle Geräte mit den zusammengehörigen Paketen aktualisieren. Alte Karten und Backups geschützt verwahren.
- Bluetooth verwendet HMAC für die gegenseitige Anmeldung und die Integrität der Bildpakete. Der Master ist auffindbar. Die Anwendung verschlüsselt die übertragenen Bilder nicht.
- Das offene WLAN dient dem Master für Zeit und Daten. Die automatische Portalbedienung ist auf die hinterlegte Telekom-Domain beschränkt. Keine Passwörter oder persönlichen Zugangsdaten in den Portalcode eintragen.
- Installationsskripte laufen mit Root-Rechten. Nur selbst erstellte oder vertrauenswürdig bezogene Pakete einsetzen. Die enthaltenen Prüfsummen erkennen Kopierfehler, sie belegen keine Urheberschaft.

Bei Fehlerberichten die betroffene Version, die Rolle und anonymisierte Schritte zur Reproduktion nennen. IP- und Bluetooth-Adressen, persönliche Hostnamen und Zugangsdaten vor dem Teilen entfernen.
