# Privacy Policy for the Matinee Apps

Effective date: 2026-12-28

This policy covers the Matinee apps for Android phones and tablets (ch.matinee.mobile), Android TV and Google TV (ch.matinee.tv), iPhone and iPad (ch.matinee.mobile) and Apple TV (ch.matinee.tv). Matinee is a self-hosted media server: you run the server yourself, and the apps are remote controls and players for your own installation. In the stores the apps are called "Matinee Mobile" and "Matinee for TV". Swissmakers GmbH publishes them, on Google Play under the developer name BernApps.

The German version follows below. / Die deutsche Fassung folgt weiter unten.

## The short version

Swissmakers does not run a central Matinee account service or collect app analytics. Your chosen server handles your library and account. Some optional features contact other services, as described below.

## What the apps do with data

- Server address: you enter the address of your own Matinee server when you connect the app. It is stored on your device so you do not have to type it again.
- For local sign-in, your credentials go to your Matinee server. If you choose a directory or external sign-in provider, your server or browser contacts that provider. The app saves a device token for future requests.
- The apps can discover Matinee servers on the local network using mDNS. If you choose a profile picture, the app uploads it to your server.
- When you set up a TV, its QR code opens a temporary HTTP page that the TV serves on your local network. The page takes the server address, your username and password and, if set up, your authentication code. They travel unencrypted over your local network to the TV, which passes them to your server and does not store them. If you scan the QR code in the phone app instead, the app sends the TV only the address of your server and approves the TV with your account on your server, so no password and no token cross the local network. The TV receives a device token of its own.
- Camera (phone app): the app uses the camera only while you scan the QR code of a TV. The picture is read on the device and is neither stored nor sent anywhere.
- Opening an online trailer in the phone or tablet app loads a player from YouTube or Vimeo. The provider receives your IP address and the requested video and may process playback data under its own policy.
- Device details: when you sign in, the app registers itself with your server as a device. It sends the device name, platform, model, operating system version, app version and a random installation ID, and it reports which video and audio formats the device can play. Your server lists the device under your account, where you can revoke it.
- Your Matinee server handles library browsing, searches, watched items, downloads and playback of your own media.
- Playback progress: while you play something, the app reports the position, the pause and stop state and the watched state to your server, so it can resume playback and keep your history. Progress recorded without a connection is stored on your device and sent when your server is reachable again.
- Error reports (phone app): when the app hits an error, it sends the error message and diagnostic log lines to the log of your server. Your server keeps the diagnostic lines only while its debug logging is on.
- Offline downloads (phone app): downloaded media is stored locally on your device for offline playback.
- Purchase (phone app): you buy the phone and tablet app in the Apple App Store or on Google Play. Apple or Google handles the payment under its own privacy policy, and we receive no payment details.
- Notifications (phone app): the app shows local notifications for download progress. There is no push service; nothing is sent to third parties.
- Car and Bluetooth controls (phone app): Android Auto and Bluetooth controls use the same device token and send their requests to your own server.
- Administrator screens (phone app): when an administrator changes artwork or browses plugins, preview images can load directly from the metadata provider or plugin source that your server names, for example TMDB. These requests carry no credentials.

## What we do not do

- No analytics or tracking SDKs, no crash reporting services.
- No advertising, no ad identifiers.
- No accounts with us, no cloud service of ours, no telemetry, no phone-home.
- No sharing or selling of data to third parties; we hold no data to share.

## App permissions

- Internet and network state: required to reach your server and to pause or retry downloads when the connection changes.
- Local network (iOS): lets the app reach a Matinee server on your home network, and a TV whose QR code you scan.
- Camera (phone app): asked for when you first scan the QR code of a TV, and used for nothing else.
- Notifications (phone app, Android 13+): shows download progress and completion.
- Foreground services (phone app, Android): keep downloads running and playback controls available while the app is in the background.
- Background audio (iOS): keeps music and audiobooks playing while the app is in the background.

## Keeping and deleting data

Signing out removes the device token from your device. Removing the app also removes its downloads. Your account, your progress and your lists stay on your Matinee server until you delete the account, in the phone app under More, Account, Delete account, or in the web app of your server. The operator of the server decides how long backups are kept. The steps are described at https://get-matinee.com/account-deletion/

## Your server, your responsibility

The Matinee server software stores your library, user accounts, devices, sign-in history with IP addresses, and watch history on the machine it runs on. That machine belongs to you or to the person who invited you; its operator is the data controller for anything stored there. The server is open source (AGPL-3.0-or-later), so anyone can inspect exactly what it does: https://github.com/getmatinee/matinee

## Children

The apps are general-purpose media players and are not directed at children. Access control, including the optional Kids mode, is configured and enforced on your own server.

## Changes

If this policy changes, the updated version is published at the same address with a new effective date.

## Contact

- Swissmakers GmbH, Riedernstrasse 58, 3027 Bern, Switzerland
- Email: feedback@get-matinee.com

---

# Datenschutzerklärung für die Matinee-Apps

Stand: 28.12.2026

Diese Erklärung gilt für die Matinee-Apps für Android-Smartphones und -Tablets (ch.matinee.mobile), Android TV und Google TV (ch.matinee.tv), iPhone und iPad (ch.matinee.mobile) sowie Apple TV (ch.matinee.tv). Matinee ist ein selbst gehosteter Medienserver: Sie betreiben den Server selbst, die Apps sind Fernbedienung und Abspieler für Ihre eigene Installation. In den Stores heissen die Apps "Matinee Mobile" und "Matinee for TV". Herausgeberin ist die Swissmakers GmbH, bei Google Play unter dem Entwicklernamen BernApps.

## Das Wichtigste in Kürze

Swissmakers betreibt keinen zentralen Matinee-Kontodienst und erhebt keine Nutzungsstatistiken der Apps. Ihr gewählter Server verwaltet Ihre Mediathek und Ihr Konto. Einige optionale Funktionen kontaktieren weitere Dienste, wie unten beschrieben.

## Was die Apps mit Daten tun

- Serveradresse: Beim Verbinden geben Sie die Adresse Ihres eigenen Matinee-Servers ein. Sie wird lokal auf dem Gerät gespeichert.
- Bei der lokalen Anmeldung gehen Ihre Zugangsdaten an Ihren Matinee-Server. Wenn Sie einen Verzeichnisdienst oder externen Anmeldedienst wählen, kontaktiert Ihr Server oder Browser diesen Dienst. Die App speichert ein Geräte-Token für spätere Anfragen.
- Die Apps können Matinee-Server im lokalen Netzwerk über mDNS finden. Wenn Sie ein Profilbild auswählen, lädt die App es auf Ihren Server hoch.
- Beim Einrichten eines Fernsehers öffnet dessen QR-Code eine vorübergehende HTTP-Seite, die der Fernseher in Ihrem lokalen Netzwerk bereitstellt. Die Seite nimmt die Serveradresse, Benutzername und Passwort sowie, falls eingerichtet, den Authentifizierungscode entgegen. Diese gehen unverschlüsselt über Ihr lokales Netzwerk an den Fernseher, der sie an Ihren Server weitergibt und nicht speichert. Wenn Sie den QR-Code stattdessen in der Smartphone-App scannen, sendet die App dem Fernseher nur die Adresse Ihres Servers und bestätigt den Fernseher mit Ihrem Konto bei Ihrem Server. Dabei gehen weder Passwort noch Token über das lokale Netzwerk. Der Fernseher erhält ein eigenes Geräte-Token.
- Kamera (Smartphone-App): Die App verwendet die Kamera nur, während Sie den QR-Code eines Fernsehers scannen. Das Bild wird auf dem Gerät ausgewertet und weder gespeichert noch übermittelt.
- Beim Öffnen eines Online-Trailers lädt die App auf dem Smartphone oder Tablet einen Player von YouTube oder Vimeo. Der Anbieter erhält Ihre IP-Adresse und die Kennung des gewählten Videos und kann Wiedergabedaten gemäss seiner Datenschutzerklärung verarbeiten.
- Geräteangaben: Bei der Anmeldung meldet sich die App bei Ihrem Server als Gerät an. Sie sendet Gerätename, Plattform, Modell, Betriebssystemversion, App-Version und eine zufällige Installations-ID und teilt mit, welche Video- und Audioformate das Gerät abspielen kann. Ihr Server listet das Gerät in Ihrem Konto, wo Sie es widerrufen können.
- Ihr Matinee-Server verarbeitet das Durchsuchen der Mediathek, Suchanfragen, den Gesehen-Status, Downloads und die Wiedergabe Ihrer eigenen Medien.
- Wiedergabefortschritt: Während der Wiedergabe meldet die App Position, Pause- und Stoppzustand sowie den Gesehen-Status an Ihren Server, damit dieser die Wiedergabe fortsetzen und Ihren Verlauf führen kann. Fortschritt ohne Verbindung wird auf dem Gerät gespeichert und gesendet, sobald Ihr Server wieder erreichbar ist.
- Fehlerberichte (Smartphone-App): Tritt in der App ein Fehler auf, sendet sie die Fehlermeldung und Diagnosezeilen an das Protokoll Ihres Servers. Ihr Server behält die Diagnosezeilen nur, solange sein Debug-Protokoll eingeschaltet ist.
- Offline-Downloads (Smartphone-App): Heruntergeladene Medien werden lokal auf dem Gerät gespeichert.
- Kauf (Smartphone-App): Sie kaufen die App für Smartphone und Tablet im Apple App Store oder bei Google Play. Apple oder Google wickelt die Zahlung nach der eigenen Datenschutzerklärung ab, und wir erhalten keine Zahlungsdaten.
- Benachrichtigungen (Smartphone-App): Die App zeigt lokale Benachrichtigungen zum Download-Fortschritt. Es gibt keinen Push-Dienst; nichts wird an Dritte übermittelt.
- Auto- und Bluetooth-Steuerung (Smartphone-App): Android Auto und Bluetooth-Steuerungen verwenden dasselbe Geräte-Token und senden ihre Anfragen an Ihren eigenen Server.
- Administrationsansichten (Smartphone-App): Wenn eine Administratorin oder ein Administrator Bilder ändert oder Plugins durchsieht, können Vorschaubilder direkt vom Metadatenanbieter oder von der Plugin-Quelle geladen werden, die Ihr Server nennt, zum Beispiel TMDB. Diese Anfragen enthalten keine Zugangsdaten.

## Was wir nicht tun

- Keine Analyse- oder Tracking-SDKs, keine Crash-Reporting-Dienste.
- Keine Werbung, keine Werbe-IDs.
- Keine Konten bei uns, kein Cloud-Dienst von uns, keine Telemetrie.
- Keine Weitergabe oder kein Verkauf von Daten an Dritte; wir besitzen keine Daten, die wir weitergeben könnten.

## App-Berechtigungen

- Internet und Netzwerkstatus: nötig, um Ihren Server zu erreichen und Downloads bei Verbindungswechseln zu pausieren oder fortzusetzen.
- Lokales Netzwerk (iOS): erlaubt der App, einen Matinee-Server in Ihrem Heimnetz zu erreichen sowie einen Fernseher, dessen QR-Code Sie scannen.
- Kamera (Smartphone-App): wird beim ersten Scannen des QR-Codes eines Fernsehers angefragt und für nichts anderes verwendet.
- Benachrichtigungen (Smartphone-App, Android 13+): zeigen Download-Fortschritt und -Abschluss an.
- Vordergrunddienste (Smartphone-App, Android): halten Downloads und Wiedergabesteuerung aktiv, während die App im Hintergrund läuft.
- Hintergrund-Audio (iOS): hält Musik und Hörbücher in Wiedergabe, während die App im Hintergrund läuft.

## Aufbewahrung und Löschung

Beim Abmelden wird das Geräte-Token von Ihrem Gerät entfernt. Wenn Sie die App entfernen, werden auch ihre Downloads gelöscht. Ihr Konto, Ihr Fortschritt und Ihre Listen bleiben auf Ihrem Matinee-Server, bis Sie das Konto löschen, in der Smartphone-App unter Mehr, Konto, Konto löschen oder in der Web-App Ihres Servers. Wie lange Sicherungen aufbewahrt werden, bestimmt die Person, die den Server betreibt. Die Schritte sind unter https://get-matinee.com/account-deletion/ beschrieben.

## Ihr Server, Ihre Verantwortung

Die Matinee-Serversoftware speichert Bibliothek, Benutzerkonten, Geräte, Anmeldeverlauf mit IP-Adressen und Wiedergabeverlauf auf dem Rechner, auf dem sie läuft. Dieser gehört Ihnen oder der Person, die Sie eingeladen hat; deren Betreiber ist für die dort gespeicherten Daten verantwortlich. Der Server ist quelloffen (AGPL-3.0-or-later): https://github.com/getmatinee/matinee

## Kinder

Die Apps sind allgemeine Medienabspieler und richten sich nicht an Kinder. Zugriffskontrolle, einschliesslich des optionalen Kindermodus, wird auf Ihrem eigenen Server konfiguriert und durchgesetzt.

## Änderungen

Änderungen dieser Erklärung werden unter derselben Adresse mit neuem Stand veröffentlicht.

## Kontakt

- Swissmakers GmbH, Riedernstrasse 58, 3027 Bern, Schweiz
- E-Mail: feedback@get-matinee.com
