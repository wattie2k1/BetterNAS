# Design: grafischer Installer (Weboberfläche im Kiosk-Browser)

Stand: 2026-12-07 (umgesetzt, auf KVM abgenommen; Abnahme auf echter Hardware offen). Umfang: Projekt.

## Absicht

Der Installer läuft heute als Textoberfläche auf tty1 (bubbletea). Auf der Linux-Konsole sind nur 16 Farben, keine
Bilder und keine Schriftgrößen möglich; das Boot-Menü (GRUB und Syslinux) hat bereits das BetterNAS-Design, der
Installer danach fällt dagegen ab. Gewünscht ist ein Installer, der aussieht wie die Weboberfläche und wie bei anderen
Distributionen grafisch startet.

## Ziele

- Der Installer zeigt dasselbe Design wie die Weboberfläche (Logo, Farben, Schriften, Komponenten).
- Er läuft vollflächig auf dem Bildschirm des Geräts, ohne Fenster, Panel oder Mauspflicht (Tastatur bleibt voll nutzbar).
- Er ist zusätzlich von einem anderen Rechner im Netz bedienbar (`http://<IP>:8080`), für NAS-Geräte ohne Monitor.
- Installationslogik, Validierung, Antworten (`Answers`) und der unbeaufsichtigte Modus bleiben unverändert.
- Ohne nutzbare Grafik (serielle Konsole, Headless, automatisierte Tests) startet weiter die Textoberfläche.

## Nicht-Ziele

- Kein neues Toolkit (Qt, GTK) und keine zweite Oberflächen-Codebasis neben der Vue-Oberfläche.
- Keine Änderung an den Installationsschritten, der Partitionierung oder dem Ergebnis der Installation.
- Kein Wayland-/X11-Desktop im installierten System; die Grafikpakete gehören nur ins Live-System.
- Kein Plymouth-Bootsplash in diesem Schritt.

## Anti-Ziele

- Kein ungeschützter Zugriff aus dem Netz: Wer im LAN die Seite erreicht, könnte sonst Platten löschen.
- Der Installer darf nie scheitern, weil die Grafik nicht startet: Rückfall auf die Textoberfläche ist Pflicht.
- Kein Passwort darf in Logs, URLs oder Browser-Speicher landen.

## Ansätze

**A. Weboberfläche im Kiosk-Browser (gewählt).** Der Installer-Prozess bekommt einen kleinen HTTP-Server mit
eingebetteter Vue-Seite. Auf dem Gerät zeigt ein Browser im Kiosk-Modus auf dem Wayland-Compositor `cage` die Seite.
Vorteil: Design und Komponenten aus `frontend/` wiederverwendbar, Fernbedienung kommt umsonst, eine Technik. Nachteil:
das ISO wird größer (Browser, Mesa).

**B. Natives Toolkit (Qt/GTK).** Zweite Oberflächen-Codebasis, größere Abhängigkeiten, nichts wiederverwendbar.
Verworfen.

**C. Framebuffer-Grafik (SDL o. ä.).** Kleiner, aber Eingabefelder, Auswahllisten, Tastaturlayouts und Texteingabe
müssten selbst gebaut werden. Verworfen.

## Aufbau

```
Live-ISO
 ├─ betternas-installer (ein Binary, ein Prozess)
 │    ├─ Installationslogik (unverändert: installer.Execute, Validate, Targets)
 │    ├─ Textoberfläche (tui, unverändert, Rückfall)
 │    └─ Web-Modus (neu): HTTP :8080, eingebettete Seite, JSON-API, Fortschritt per WebSocket
 ├─ cage + Kiosk-Browser → http://127.0.0.1:8080
 └─ installer-session.sh: wählt Grafik oder Text
```

- **Binary:** Neuer Modus `betternas-installer --web`, Paket `internal/installer/web`. Es nutzt dieselben `Deps` wie die
  Textoberfläche (Targets, Interfaces, Keymap, Install, Reboot). Antworten aus der Seite gehen durch dieselbe
  Validierung wie in `answers.go`/`validate.go`; die Seite validiert nur zur Anzeige.
- **API:** `GET /api/state` (Datenträger, Netzwerkkarten, Sprachen, Tastaturen, Version), `POST /api/validate`
  (einzelner Schritt), `POST /api/install` (Antworten, startet), `GET /api/progress` (WebSocket: Schritt, Prozent,
  Fehler), `POST /api/reboot`. Es läuft immer höchstens eine Installation.
- **Seite:** Zweiter Einstieg `installer.html` im bestehenden `frontend/` (Vite mit zwei Seiten), gemeinsame
  `style.css` und Design-Tokens, PrimeVue-Komponenten. Das Ergebnis wird per `go:embed` ins Installer-Binary
  eingebettet. Keine schweren Pakete (kein Monaco, noVNC, xterm). Die neun Schritte wie heute, dazu Willkommen und
  Fortschritt/Fertig. Logo und Verlauf wie im Boot-Menü.
- **Zugriffsschutz:** Verbindungen von `127.0.0.1` (die Kiosk-Sitzung) sind frei. Verbindungen aus dem Netz brauchen
  einen einmaligen sechsstelligen Code, den die Kiosk-Sitzung und die Textkonsole anzeigen. Ohne Code antwortet der
  Server nur mit der Eingabeseite für den Code. Der Code gilt je Prozessstart; nach drei Fehlversuchen kurze Sperre.
- **Live-Image:** Pakete `cage`, ein Browser, Mesa-Software-Rendering (`libgl1-mesa-dri`, funktioniert mit virtio-gpu,
  QXL, Bochs), `seatd`, passende Schriften (DejaVu oder Inter). Neuer systemd-Dienst
  `betternas-installer-gui.service` (Ersatz für den TUI-Dienst auf tty1): startet den Installer im Web-Modus und `cage`
  als Benutzer mit `seatd`. `installer-session.sh` prüft vorher, ob ein DRM-Gerät (`/dev/dri/card*`) da ist und die
  Pakete vorhanden sind; sonst Textoberfläche. Springt `cage` innerhalb weniger Sekunden mehrfach ab, startet der Dienst die
  Textoberfläche (Rückfall).
- **Tastatur:** `cage` liest das Layout aus `XKB_DEFAULT_LAYOUT` beim Start. Die Layout-Wahl im Installer schreibt
  die Auswahl nach `/run/betternas/xkb` und startet `cage` neu; die Seite bleibt erhalten, weil sie im Installer-Prozess
  liegt. Der Zustand der Eingaben liegt im Browser-Speicher der Sitzung, ohne Passwörter.

## Browser (Spike am 2026-12-06)

Getestet in einem Debian-trixie-Container (amd64) mit `cage` im Headless-Modus (Software-Rendering, pixman/llvmpipe) und
der echten Vue-Oberfläche (`frontend/dist`, Login-Seite mit PrimeVue, Verläufen und Weichzeichner), per `grim`
abgebildet. Die Größen sind die installierte Größe aller zusätzlich gezogenen Pakete (ohne Recommends), also ohne
Kompression; im Live-System fallen ca. 60 MB weg, weil libc, systemd und coreutils schon da sind.

| Browser | Ergebnis | Zusätzlich installiert | Größte Posten |
|---|---|---|---|
| `cog` (WPE WebKit 0.18) | Seite wird korrekt und pixelgleich zu Chromium dargestellt, Sandbox nur mit Container-Rechten (`--privileged`) | ca. 561 MB | libllvm19 127 MB (Mesa), libwpewebkit 120 MB, mesa-libgallium 42 MB, libicu 37 MB, libflite 28 MB |
| Chromium 156 | Wie `cog`; zeigt im Kiosk eine Übersetzungsleiste (abschaltbar per Startoption) | ca. 768 MB | chromium 324 MB, libllvm19 127 MB, chromium-common 67 MB, mesa 42 MB |

Beobachtungen:

- Beide Browser stellen die Oberfläche richtig dar. `cog` ist rund 200 MB kleiner und hat keine Übersetzungsleiste.
  Die Entscheidung fällt auf **`cog`**, Chromium bleibt als Reserve, falls ein Bauteil der Oberfläche in WebKit
  Probleme macht.
- Rund 200 MB der Größe gehören zu Mesa (libllvm19 und libz3 für llvmpipe), nicht zum Browser. Das lässt sich
  vielleicht mit einem Renderer ohne LLVM drücken (z. B. Mesa-Treiber nur für virtio-gpu/QXL/Bochs); ungeprüft.
- Auf dem ISO ist die Zunahme geschätzt (ca. 35 bis 40 % des Installierten nach Squashfs-Kompression): etwa 200 MB mit
  `cog`. Gemessen ist das nicht.
- **Nicht geprüft:** Tastatureingabe, WebSocket, Auswahllisten und das Verhalten mit echter virtio-gpu in UTM. Das
  braucht ein ISO und ist der nächste Schritt (Umsetzung beginnt mit einem Prototyp-ISO).

## Prototyp-ISO (Spike am 2026-12-06, `0.7.4+spike1`)

Ein ISO mit `cage`, `cog`, Mesa und einer Testseite (Verlauf, Weichzeichner, Eingabefelder, Auswahlliste, animierter
Balken) auf tty7, gestartet von einem systemd-Dienst. In UTM (QEMU, x86 emuliert, virtio-gpu, 1280x800) geprüft.

- **Grafik funktioniert:** `cage` und `cog` starten auf der virtio-gpu, die Seite erscheint vollflächig in 1280x800 mit
  Verlauf, Weichzeichner und Animation. Das Boot-Design setzt sich damit im Installer fort.
- **Größe gemessen:** ISO 1155 MB statt 991 MB, also **+164 MB** (rund 17 %).
- **Eingaben kommen an:** Mausklick fokussiert Felder, Tab wechselt den Fokus, Zeichen erscheinen. Unter der
  x86-Emulation hängt das System aber so, dass Tastendrücke verspätet verarbeitet werden und der Wiederholmodus
  einsetzt (ein `a` wurde hunderte Male wiederholt). Das ist ein Emulationseffekt (die ersten ca. zwei Minuten nach
  dem Start und danach jede Animation sind langsam) und auf echter Hardware nicht zu erwarten, aber hier nicht
  belegt.
- **Nicht geprüft:** Umlaute und Sonderzeichen mit dem Layout `de`, Umschalten des Tastaturlayouts, WebSocket,
  Auswahlliste mit Tastatur, `cog`-Sandbox (der Prototyp schaltet sie ab und läuft als root; im echten Dienst läuft
  der Browser als eigener Benutzer mit Sandbox oder der Installer-Prozess ohne diese Rechte).
- **Folgerung für den Entwurf:** Für Tastatur und Layout brauchen wir einen Test auf echter Hardware oder eine
  weniger belastete VM. Die Seite des Installers sollte keine Dauer-Animationen und möglichst kein `backdrop-filter`
  enthalten, damit die Software-Darstellung auf schwachen Geräten flüssig bleibt.

## Abnahme (2026-12-07, `0.7.5+gui7`, QEMU/KVM mit Standard-VGA, Tastatur über Scancodes)

Bestanden:

- Assistent vollständig per Tastatur bedient, installiert, neu gestartet; Anmeldung in der Weboberfläche mit einem
  Passwort aus Umlauten, `ß` und Sonderzeichen gelingt (falsches Passwort: 401).
- Kiosk startet mit `de`; Wechsel auf `us` und zurück wirkt, der Stand des Assistenten bleibt erhalten.
- Zugriff von außen: ohne Code 401 für Zustand, Installation und Neustart; mit Code installierbar; zweiter Start 409;
  ein neu verbundener Client sieht während der Installation sofort den aktuellen Schritt.

Bei der Abnahme gefunden und behoben:

- Im Live-System scheiterte jeder Tastaturwechsel (`loadkeys de` ohne Layoutdateien), der Kiosk blieb auf US, ein
  deutsches Passwort wäre falsch gespeichert worden. Jetzt `ckbcomp | loadkeys -u -`, Kiosk-Standard `de`, Fehler werden
  angezeigt. Die letzte Korrektur (`-u`) ist per Shell in der VM geprüft, aber noch in keinem ISO enthalten.

Offene Funde:

- Auf Listenschritten führt `Enter` nicht weiter; man muss mit `Tab` zu „Weiter“.
- Nach dem Wechsel der Seite bleibt der Fokus teils auf „Weiter“; das erste Eingabefeld ist dann nicht aktiv.
- `Strg+Alt+F2` wechselt aus dem Kiosk nicht auf eine Konsole.
- Mit `virtio-gpu` ohne Anzeige hinkte das Bild beim Test hinterher (Bildschirmfoto); in UTM war das nicht zu sehen.
- Nicht geprüft: echte Hardware, `cog`-Sandbox im laufenden System.

## Was dem Bauenden bleibt

- Feinheiten der Seite (Schrittfolge, Texte aus dem vorhandenen i18n).
- Genaue Pakete für Wayland/Mesa auf den Zielgeräten (amd64 und arm64).
- Teststrategie: Go-Tests für die API (httptest, Schritt für Schritt wie `model_test.go`), Vitest für die Seite,
  Ende-zu-Ende in UTM/QEMU (Kiosk startet, Installation läuft durch, Rückfall bei fehlendem DRM).

## Offene Punkte

1. Soll der Code für den Netzzugriff auch ganz abschaltbar sein (`--no-remote`)? Vorschlag: ja, als Kernel-Parameter
   `betternas.remote=0`.
2. Soll die Textoberfläche dauerhaft gepflegt werden oder später entfallen? Vorschlag: gepflegt, weil sie der Rückfall
   und der Weg für serielle Geräte ist.
3. Lage des Ports: 8080 gewählt, weil das Live-System keinen anderen Dienst auf 80 betreibt, aber noch nicht geprüft.
