# Sicherheit

## Version und Meldeweg

Die aktuelle Testversion ist 0.1.12 Beta. Nach Freischaltung von **Private vulnerability reporting** im GitHub-Projekt kannst du unter **Security → Advisories → Report a vulnerability** einen privaten Bericht einreichen. Die Adresse `example.invalid` in den historischen Plugin-Metadaten dient der Upgrade-Identität.

Bitte gib Plugin- und LoxBerry-Version, Architektur, den betroffenen Bereich und erwartetes sowie beobachtetes Verhalten an. Entferne Schlüssel, Passwörter, öffentliche IP-Adressen und produktive SKIs aus Anhängen.

## Vertrauensgrenzen

- SHIP lauscht auf dem eingestellten TCP-Port systemweit. Erlaube IPv4- und IPv6-Zugriff über die Host- oder VLAN-Firewall nur aus dem vorgesehenen EEBUS-Netz. Die Auswahl der Schnittstelle im Plugin begrenzt die mDNS-Erkennung.
- Verwende im Broker getrennte Konten und ACLs für Bridge und EMS. Bevorzuge `ssl://` mit einem vom LoxBerry vertrauten Zertifikat und passendem Hostnamen. `tcp://` überträgt MQTT-Daten und Zugangsdaten unverschlüsselt.
- Beschränke Zugriff auf LoxBerry-Administration, MQTT-Verkehr, lokale Plugin-Konfiguration und Sicherungen auf die vorgesehenen Benutzer. `identity.pem` enthält den privaten Schlüssel, `bridge.json` kann das MQTT-Passwort enthalten.
- EMS-Eingaben und Protokolleinträge belegen keine Anlagenreaktion. Die EMS-Steuerung muss Kommunikationsverlust und veraltete Daten selbst erkennen. Die Beta enthält keine bestätigte §-14a-Konformität.
