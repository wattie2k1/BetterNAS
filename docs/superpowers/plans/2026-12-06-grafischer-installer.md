# Grafischer Installer Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Der Installer läuft auf dem Gerät als Vollbild-Weboberfläche im BetterNAS-Design (cage + cog) und ist mit Code auch aus dem Netz bedienbar; ohne Grafik startet weiter die Textoberfläche.

**Architecture:** `betternas-installer --web` liefert eine eingebettete Vue-Seite und eine kleine JSON/WebSocket-API über dieselben `Deps`-Funktionen wie die Textoberfläche (`installer.PlanLayout`, `installer.Execute`, `Answers.Validate`). Ein Zugriffsfilter lässt nur Loopback frei, alles andere braucht einen einmaligen Code. Im Live-Image startet ein Dienst `cage`+`cog` als unprivilegierter Benutzer; `installer-session.sh` wählt Grafik oder Text.

**Tech Stack:** Go 1.25 (`net/http`, `github.com/coder/websocket`, `embed`), Vue 3 + PrimeVue + Pinia + Vitest (vorhanden), Vite (zweiter Einstieg), systemd, live-build, `cage`, `cog` (WPE WebKit), `seatd`.

**Spec:** `docs/superpowers/specs/2026-12-06-grafischer-installer-design.md`

## Global Constraints

- Installationslogik, `Answers`, `Validate`, `CheckUnattended`, unbeaufsichtigter Modus und Textoberfläche (`internal/installer/tui`) bleiben unverändert in ihrem Verhalten.
- Browser: **`cog`**; Chromium nur als Reserve (nicht Teil dieses Plans).
- Port **8080** für die Installer-API (nur Live-System); Kiosk lädt `http://127.0.0.1:8080/`.
- Zugriff aus dem Netz: einmaliger **sechsstelliger Code**, nach **drei** Fehlversuchen **30 s** Sperre; Loopback (`127.0.0.1`, `::1`) ist frei; Kernel-Parameter `betternas.remote=0` schaltet Netzzugriff ganz ab.
- Keine Dauer-Animationen und kein `backdrop-filter` in der Installer-Seite (Software-Rendering auf schwachen Geräten).
- Passwörter nie in Logs, URLs, Antworten der API, `localStorage`/`sessionStorage`.
- Prototyp-Dateien (`image/live/includes.chroot/usr/share/betternas/spike/`, `betternas-spike-gui.service`, deren Symlink) entfallen mit Task 7.
- Texte: Deutsch mit korrekten Umlauten, Englisch als zweite Sprache (Schlüssel wie in `internal/installer/tui/i18n.go`).
- Sprache der Commits und Kommentare: Deutsch, Konvention `feat(image): …` / `feat(installer): …`.

## Review Focus

1. Ein Client aus dem Netz ohne Code erreicht `POST /api/install`, `/api/reboot` und `/api/progress` nicht (401) → Test in Task 2.
2. Zwei gleichzeitige `POST /api/install` starten nur eine Installation (409) → Task 1.
3. Ein Client, der die Seitenvalidierung überspringt, kann mit ungültigen Antworten oder ohne `confirmWipe` nichts installieren (422) → Task 1.
4. Seite wird mitten in der Installation neu geladen (Kiosk-Neustart, zweiter Browser): `/api/progress` liefert sofort den aktuellen Stand statt eines leeren Balkens → Task 1.
5. Passwort taucht weder im Installer-Log, noch in `/api/state`, noch in Fortschrittsnachrichten auf → Task 1.

---

## File Structure

| Datei | Verantwortung |
|---|---|
| `backend/internal/installer/web/server.go` (neu) | `Deps`, `Server`, Routen, JSON-Typen, Installationszustand |
| `backend/internal/installer/web/access.go` (neu) | Code, Loopback-Prüfung, Sperre, Cookie, Middleware |
| `backend/internal/installer/web/assets.go` (neu) | `go:embed all:dist`, SPA-Auslieferung |
| `backend/internal/installer/web/dist/.gitkeep` (neu) | leeres Ziel der Seitenbuilds |
| `backend/cmd/betternas-installer/main.go` | Flags `--web`, `--listen`, Verdrahtung, Codeanzeige |
| `frontend/installer.html`, `frontend/vite.installer.config.ts` | zweiter Einstieg und Build nach `dist/` des Go-Pakets |
| `frontend/src/installer/` (neu) | `main.ts`, `InstallerApp.vue`, `store.ts`, `api.ts`, `i18n.ts`, `steps/*.vue`, `ProgressView.vue`, `CodeGate.vue` |
| `image/live/includes.chroot/usr/lib/betternas/installer-mode.sh` (neu) | `choose_mode` (testbar) |
| `image/live/includes.chroot/usr/lib/betternas/installer-session.sh` | wählt Modus, startet Web-Installer und Kiosk, Rückfall |
| `image/live/includes.chroot/etc/systemd/system/betternas-installer-kiosk.service` (neu) | `cage`+`cog` als `bnas-kiosk` |
| `image/packages/live-gui.list`, `image/build-iso.sh`, `Makefile` | Pakete, Reihenfolge der Builds |
| `test/image/e2e-gui.sh` (neu) | Ende-zu-Ende des Web-Modus in QEMU |

---

### Task 1: API des Web-Installers

**Files:**
- Create: `backend/internal/installer/web/server.go`
- Test: `backend/internal/installer/web/server_test.go`

**Interfaces:**
- Produces:
  - `type Deps struct { Targets []installer.Target; Interfaces []string; ApplyKeymap func(keymap string) error; Timezones func(string) bool; Install func(ctx context.Context, l installer.Layout, a installer.Answers, p installer.Progress) error; Reboot func() error; LogPath string; Version string }` (gleiche Felder wie `tui.Deps`, dazu `Version`).
  - `func New(d Deps) *Server` und `func (s *Server) Handler() http.Handler` (nur `/api/*`, ohne Zugriffsfilter und ohne Seite).
  - Routen: `GET /api/state` → `{version, targets[{device,model,sizeBytes,rotational,hasData,warning}], interfaces[], languages[], keymaps[], defaults(Answers ohne adminPassword), minRootSizeGiB}`; `POST /api/validate` `{step, answers}` → `{errors:[{field,message}]}`; `POST /api/keymap` `{keymap}` → 204 (ruft `ApplyKeymap`); `POST /api/install` `{answers}` → 202; `GET /api/progress` (WebSocket) sendet `{state:"idle|running|done|failed", step, percent, error}`; `POST /api/reboot` → 204.
  - `validate`-Schritte → Felder für `Answers.ValidateFields`: `language`→`language`, `keymap`→`keymap`, `timezone`→`timezone`, `layout`→`rootSizeGiB`, `hostname`→`hostname`, `network`→`net`, `admin`→`adminUser`,`adminPassword`; unbekannter Schritt → 400.
- Consumes: `installer.Answers.ValidateFields`, `installer.CheckUnattended(a, targets, tz) error`, `installer.PlanLayout(t, a)`.

- [ ] **Step 1: Failing tests** in `server_test.go` mit `httptest` und einem `Deps` aus Fakes. Namen und Zusicherungen:
  - `TestStateOmitsPassword`: `defaults.adminPassword` fehlt im JSON.
  - `TestValidateStepReturnsFieldErrors`: Schritt `hostname` mit `"Foo_Bar"` → Fehler mit `field=="hostname"`; Schritt `bogus` → 400.
  - `TestInstallRejectsInvalidAnswers` (Review Focus 3): leere Antworten → 422, `Install` nie aufgerufen; gültige Antworten ohne `confirmWipe` → 422.
  - `TestInstallRunsOnceAndRejectsSecond` (Review Focus 2): `Install` blockiert auf einem Kanal; erster POST 202, zweiter 409, `Install` genau einmal aufgerufen.
  - `TestProgressReplaysCurrentState` (Review Focus 4): nach `Progress("Formatieren", 40)` empfängt ein neu verbundener WebSocket-Client sofort `{state:"running", step:"Formatieren", percent:40}`; nach Ende `state:"done"`, bei Fehler `state:"failed"` mit `error`.
  - `TestPasswordNeverLogged` (Review Focus 5): Installation mit Passwort `s3cret-Pw!`; Server mit einem `log`-Puffer: der Puffer enthält das Passwort nicht, auch `GET /api/state` und alle Fortschrittsnachrichten nicht.
  - `TestKeymapCallsApply`: `POST /api/keymap {"keymap":"de-nodeadkeys"}` → 204 und Fake sieht `de-nodeadkeys`; unbekanntes Layout → 400.

- [ ] **Step 2: Tests laufen und scheitern** — `cd backend && go test ./internal/installer/web/` → FAIL (Paket fehlt).
- [ ] **Step 3: `Deps`, `New`, `Handler` implementieren** (`net/http` mit `http.ServeMux` und Methodenmustern; JSON-Typen im selben File). Installation läuft in einer Goroutine, letzter Zustand unter einem `sync.Mutex`; WebSocket mit `github.com/coder/websocket` (schon in `go.mod`), Zustandsänderungen per Kanal an alle Verbundenen. `POST /api/install` prüft zuerst `CheckUnattended`, dann `PlanLayout`. Fehlertexte aus `FieldError.Message`.
- [ ] **Step 4: Tests grün** — `cd backend && go vet ./internal/installer/web/ && go test ./internal/installer/web/` → ok.
- [ ] **Step 5: Commit** — `git add backend/internal/installer/web && git commit -m "feat(installer): API des Web-Installers"`.

### Task 2: Zugriffsschutz (Code, Loopback, Sperre)

**Files:**
- Create: `backend/internal/installer/web/access.go`
- Test: `backend/internal/installer/web/access_test.go`

**Interfaces:**
- Produces:
  - `func NewAccess(remote bool) *Access`; `func (a *Access) Code() string` (sechs Ziffern, `crypto/rand`, je Prozess fest).
  - `func (a *Access) Middleware(next http.Handler) http.Handler`: Loopback-Quelladresse → durchlassen. Sonst: `remote==false` → alle `/api/*` mit 403; `remote==true` → `POST /api/unlock` `{code}` prüft den Code und setzt Cookie `bnas_inst` (zufälliger Token, `HttpOnly`, `SameSite=Strict`), `GET /api/access` → `{required:true, unlocked:bool}`; alle anderen `/api/*` brauchen gültiges Cookie, sonst 401. Nicht-`/api/`-Pfade (die Seite) bleiben frei.
  - Sperre: drei falsche Codes von einer Adresse → weitere `unlock`-Versuche dieser Adresse 30 s lang 429. Die Uhr ist injizierbar: `func (a *Access) WithClock(now func() time.Time) *Access`.

- [ ] **Step 1: Failing tests** (Handler mit Dummy `next`, `httptest` mit gesetztem `RemoteAddr`):
  - `TestLoopbackNeedsNoCode`: `127.0.0.1:5000` und `[::1]:5000` → `POST /api/install` erreicht `next`.
  - `TestRemoteWithoutCodeIsRejected` (Review Focus 1): `192.168.1.20:5000` → `/api/install`, `/api/reboot`, `/api/progress`, `/api/state` je 401, `next` nie aufgerufen; `GET /` erreicht `next`.
  - `TestUnlockWithCodeSetsCookie`: richtiger Code → 204 und Cookie; mit Cookie erreicht `/api/state` `next`; Cookie eines anderen Prozessstarts (zweites `NewAccess`) → 401.
  - `TestLockoutAfterThreeWrongCodes`: dritter Fehlversuch → vierter Versuch (auch mit richtigem Code) 429; nach 31 s (Fake-Uhr) wieder möglich.
  - `TestRemoteDisabled`: `NewAccess(false)`: Remote auf `/api/state` → 403, auch mit gültigem Code-Versuch.
  - `TestCodeFormat`: `Code()` passt auf `^[0-9]{6}$` und ist bei wiederholtem Aufruf gleich.

- [ ] **Step 2: Scheitern** — `go test ./internal/installer/web/ -run 'TestLoopback|TestRemote|TestUnlock|TestLockout|TestCode'` → FAIL.
- [ ] **Step 3: Implementieren.** Token- und Codevergleich mit `subtle.ConstantTimeCompare`; Fehlversuche je `RemoteAddr`-Host in einer Map unter Mutex.
- [ ] **Step 4: Grün** — `go test ./internal/installer/web/` → ok.
- [ ] **Step 5: Commit** — `git commit -m "feat(installer): Zugriffsschutz des Web-Installers mit einmaligem Code"`.

### Task 3: Einbettung der Seite, Server-Modus im Installer

**Files:**
- Create: `backend/internal/installer/web/assets.go`, `backend/internal/installer/web/dist/.gitkeep`, `frontend/installer.html`, `frontend/vite.installer.config.ts`, `frontend/src/installer/main.ts`, `frontend/src/installer/InstallerApp.vue` (Platzhalter „BetterNAS Installer“)
- Modify: `backend/cmd/betternas-installer/main.go`, `Makefile`, `.gitignore`
- Test: `backend/internal/installer/web/assets_test.go`

**Interfaces:**
- Produces:
  - `func Site() http.Handler` in `assets.go`: liefert die eingebetteten Dateien (`//go:embed all:dist`); unbekannte Pfade ohne `/api/` fallen auf `index.html` zurück; ohne gebaute Seite (nur `.gitkeep`) antwortet `/` mit 503 und dem Text „Seite nicht gebaut“.
  - `func (s *Server) Routes(acc *Access) http.Handler`: `acc.Middleware` um `Handler()` für `/api/` und `Site()` für alles andere.
  - Flags im Installer: `--web` (Web-Modus), `--listen` (Standard `:8080`), `--no-remote` (setzt `NewAccess(false)`). Im Web-Modus: Code und URLs auf stdout (tty1) ausgeben: `Weboberfläche: http://<IP>:8080  Code: 123456`; Textoberfläche läuft dann nicht. Ohne `--web` unverändert.
  - Makefile-Ziel `web-installer`: `cd frontend && npm ci && npx vite build -c vite.installer.config.ts`; `iso` hängt davon ab (vor dem `go build`). Ausgabe: `backend/internal/installer/web/dist/`, `base: './'`, `.gitignore` ignoriert `backend/internal/installer/web/dist/*` außer `.gitkeep`.

- [ ] **Step 1: Failing tests** (`TestSiteServesIndexAndFallsBack` mit `fstest.MapFS`-Variante von `Site`, z. B. `siteFrom(fs.FS) http.Handler`; `TestSiteWithoutBuildReturns503`; `TestRoutesProtectsAPIButNotSite`: Remote ohne Cookie → `/` 200, `/api/state` 401).
- [ ] **Step 2: Scheitern** — `go test ./internal/installer/web/ -run TestSite` → FAIL.
- [ ] **Step 3: Implementieren** (`assets.go`, `Routes`, Flags in `main.go`; im Web-Modus `Install`-Dep und `ApplyKeymap` wie in der Textoberfläche; Keymap zusätzlich nach `/run/betternas/xkb` schreiben, siehe Task 6). Platzhalterseite und Vite-Konfiguration anlegen.
- [ ] **Step 4: Prüfen** — `make web-installer && cd backend && go vet ./... && go test ./... ` → ok; `cd backend && go run ./cmd/betternas-installer --web --listen 127.0.0.1:18080 --squashfs /dev/null` und `curl -s http://127.0.0.1:18080/ | grep -c 'BetterNAS Installer'` → `1`.
- [ ] **Step 5: Commit** — `git commit -m "feat(installer): Seite einbetten und Web-Modus im Installer"`.

### Task 4: Assistent der Seite (Schritte 1–9)

**Files:**
- Create: `frontend/src/installer/api.ts`, `store.ts`, `i18n.ts`, `steps/{Welcome,Keymap,Timezone,Disk,Layout,Hostname,Network,Admin,Summary}.vue`
- Modify: `frontend/src/installer/InstallerApp.vue`
- Test: `frontend/src/__tests__/installer-store.test.ts`, `frontend/src/__tests__/installer-steps.test.ts`

**Interfaces:**
- Produces:
  - `api.ts`: `getState(): Promise<State>`, `validate(step: string, answers: Answers): Promise<FieldError[]>`, `setKeymap(k: string): Promise<void>`, `install(a: Answers): Promise<void>`, `reboot(): Promise<void>` (Typen wie die JSON-Typen aus Task 1).
  - `store.ts` (Pinia, `useInstaller`): `step` (0–8), `answers`, `errors`, `next(): Promise<void>` (validiert den Schritt über `api.validate`, geht nur ohne Fehler weiter), `back()`, `confirmAndInstall()` (setzt `confirmWipe = answers.targetDevice` und ruft `api.install`). Passwörter nur im Store, **nicht** persistiert; übrige Antworten in `sessionStorage` unter `bnas-installer`.
  - `i18n.ts`: `t(key)` mit den Texten aus `internal/installer/tui/i18n.go` (de, en) für Schritte, Felder, Hinweise.
- Consumes: JSON-Typen aus Task 1.

- [ ] **Step 1: Failing tests** (Vitest, `api` per `vi.mock`): `next() blockiert bei Validierungsfehlern und zeigt sie`, `next() geht bei leerer Fehlerliste weiter`, `back() ändert Antworten nicht`, `Passwort steht nach einem Neuladen (Store neu aus sessionStorage) nicht mehr da` (Review Focus 5), `confirmAndInstall setzt confirmWipe auf das Zielgerät`, Schritt `Keymap`: Wechsel ruft `setKeymap`, `Disk`: ohne Datenträger Hinweis `disk.none` und kein Weiter.
- [ ] **Step 2: Scheitern** — `cd frontend && npx vitest run src/__tests__/installer-` → FAIL.
- [ ] **Step 3: Implementieren.** Design: Hintergrund und Tokens aus `frontend/src/style.css`, Logo wie `frontend/public/favicon.svg`, Karte ohne `backdrop-filter`, Fokusring Indigo, Tastatur: Enter = weiter, Esc = zurück, Pfeile in Auswahllisten; PrimeVue-Komponenten wie in `LoginView.vue`.
- [ ] **Step 4: Grün** — `cd frontend && npx vitest run && npx vue-tsc --noEmit` → ok.
- [ ] **Step 5: Commit** — `git commit -m "feat(installer): Assistent der grafischen Oberfläche"`.

### Task 5: Fortschritt, Ergebnis, Codeeingabe

**Files:**
- Create: `frontend/src/installer/ProgressView.vue`, `CodeGate.vue`, `progress.ts`
- Modify: `frontend/src/installer/InstallerApp.vue`, `api.ts`
- Test: `frontend/src/__tests__/installer-progress.test.ts`

**Interfaces:**
- Produces: `connectProgress(onMsg: (m: ProgressMsg) => void): () => void` in `progress.ts` (WebSocket `/api/progress`, verbindet bei Abbruch nach 1 s neu), `api.ts`: `access(): Promise<{required: boolean; unlocked: boolean}>`, `unlock(code: string): Promise<'ok'|'wrong'|'locked'>`. `InstallerApp` zeigt: `CodeGate` (wenn `required && !unlocked`), sonst Assistent; bei `state:"running"` sofort `ProgressView` (auch nach Neuladen, Review Focus 4); `done` → Hinweis und Knopf „Neu starten“ (`api.reboot`); `failed` → Fehlertext und Knopf „Zurück zur Zusammenfassung“.

- [ ] **Step 1: Failing tests:** `zeigt Fortschrittsbalken mit Prozent aus der Nachricht`, `zeigt bei state=running direkt den Fortschritt ohne Assistent`, `Fehler zeigt Text und Zurück-Knopf`, `CodeGate: 'wrong' zeigt Fehlermeldung, 'locked' zeigt Sperrhinweis, 'ok' lädt den Zustand`, `Balken nutzt keine CSS-Animation` (kein `animation`/`transition` im gerenderten Stil des Balkens).
- [ ] **Step 2–4:** scheitern, implementieren (Balken: statische Breite, Verlauf Indigo→Cyan→Magenta), grün — `cd frontend && npx vitest run && npx vue-tsc --noEmit`.
- [ ] **Step 5: Commit** — `git commit -m "feat(installer): Fortschritt, Ergebnis und Codeeingabe"`.

### Task 6: Moduswahl, Rückfall und Tastaturlayout im Live-System

**Files:**
- Create: `image/live/includes.chroot/usr/lib/betternas/installer-mode.sh`, `image/tests/installer-mode-test.sh`
- Modify: `image/live/includes.chroot/usr/lib/betternas/installer-session.sh`, `backend/cmd/betternas-installer/main.go` (Keymap-Datei)
- Test: `image/tests/installer-mode-test.sh`

**Interfaces:**
- Produces: `choose_mode` in `installer-mode.sh` (wird gesourct): liest `CMDLINE_FILE` (Standard `/proc/cmdline`), `DRI_DIR` (Standard `/dev/dri`), nutzt `command -v cage cog` und gibt `gui` oder `text` aus. `text`, wenn `betternas.text` in der Kommandozeile steht, kein `card*` in `DRI_DIR` liegt oder `cage`/`cog` fehlen. `remote_flag` gibt `--no-remote`, wenn `betternas.remote=0` in der Kommandozeile steht.
- `installer-session.sh`: bei `gui` startet `betternas-installer --web [--no-remote]` (Ausgabe auf tty1) und `systemctl start betternas-installer-kiosk`; endet der Kiosk-Dienst dreimal innerhalb von 30 s, wird der Web-Installer beendet und `betternas-installer` (Text) gestartet.
- Keymap: `ApplyKeymap` im Web-Modus schreibt `XKB_DEFAULT_LAYOUT=<layout>` und `XKB_DEFAULT_VARIANT=<variante>` (aus `Answers.XKB()`) nach `/run/betternas/xkb` und startet den Kiosk neu (`systemctl restart betternas-installer-kiosk`); die Seite lädt dabei neu und holt den Zustand aus `sessionStorage`.

- [ ] **Step 1: Failing Shell-Test** `installer-mode-test.sh` (POSIX `sh`, Stubs in einem Temp-Ordner im `PATH`): `gui` bei vorhandenem `card0` und beiden Programmen; `text` bei `betternas.text`; `text` ohne `card0`; `text` ohne `cog`; `remote_flag` mit/ohne `betternas.remote=0`. Ausgabe `OK`/`FAIL <Fall>`, Exit ≠ 0 bei Fehler.
- [ ] **Step 2: Scheitern** — `sh image/tests/installer-mode-test.sh` → FAIL.
- [ ] **Step 3: Implementieren** (`installer-mode.sh`, `installer-session.sh`; Go: Keymap-Datei, Unit-Test `TestKeymapWritesXKBFile` mit `t.TempDir()` für den Pfad, Pfad über Variable in `main.go`).
- [ ] **Step 4: Grün** — `sh image/tests/installer-mode-test.sh && shellcheck image/live/includes.chroot/usr/lib/betternas/*.sh image/tests/*.sh && cd backend && go test ./cmd/...` → ok.
- [ ] **Step 5: Commit** — `git commit -m "feat(image): Moduswahl mit Rückfall auf die Textoberfläche"`.

### Task 7: Kiosk-Dienst und Pakete im Live-Image

**Files:**
- Create: `image/live/includes.chroot/etc/systemd/system/betternas-installer-kiosk.service`, `image/live/hooks/0910-kiosk-user.hook.chroot`
- Modify: `image/packages/live-gui.list`, `image/build-iso.sh`
- Delete: `image/live/includes.chroot/usr/share/betternas/spike/`, `betternas-spike-gui.service`, deren `multi-user.target.wants`-Symlink

**Interfaces:**
- `betternas-installer-kiosk.service`: `User=bnas-kiosk`, `RuntimeDirectory=bnas-kiosk`, `EnvironmentFile=-/run/betternas/xkb`, `Environment=XDG_RUNTIME_DIR=/run/bnas-kiosk`, `TTYPath=/dev/tty7`, `PAMName=login`, `ExecStart=/usr/bin/cage -- /usr/bin/cog http://127.0.0.1:8080/`, `Restart=on-failure`, `StartLimitBurst=3`, `StartLimitIntervalSec=30`; **ohne** `WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS`. Der Hook legt den Benutzer `bnas-kiosk` in den Gruppen `video`, `input`, `render`, `seat` an; `seatd` läuft als Dienst.
- `live-gui.list` entspricht dem Prototyp ohne `busybox` (die Seite liefert der Installer).

- [ ] **Step 1: Prüfung vorbereiten** — `image/tests/check-rootfs.sh` ist Rootfs-spezifisch; stattdessen Shell-Test `image/tests/kiosk-unit-test.sh`: Datei enthält `User=bnas-kiosk`, enthält nicht `DISABLE_SANDBOX`, Paketliste enthält `cage`, `cog`, `seatd`, `libgl1-mesa-dri`, `xkb-data`, Prototyp-Dateien existieren nicht mehr. Scheitern: `sh image/tests/kiosk-unit-test.sh` → FAIL.
- [ ] **Step 2: Umsetzen** (Dateien anlegen/löschen, `build-iso.sh` kopiert den Hook).
- [ ] **Step 3: Test grün** — `sh image/tests/kiosk-unit-test.sh && shellcheck image/live/hooks/*.hook.chroot` → ok.
- [ ] **Step 4: ISO bauen und in UTM prüfen** — `make remote VERSION=0.7.5+gui1 MODES=""`, in UTM starten: Kiosk zeigt den Assistenten, Maus und Tab funktionieren, `cog` läuft mit Sandbox (`ps` auf Alt+F2: Prozess `bwrap` vorhanden, Benutzer `bnas-kiosk`). Ergebnis (inkl. ISO-Größe) in `docs/superpowers/specs/2026-12-06-grafischer-installer-design.md` unter „Prototyp-ISO“ ergänzen.
- [ ] **Step 5: Commit** — `git commit -m "feat(image): Kiosk-Dienst mit cage und cog für den grafischen Installer"`.

### Task 8: Ende-zu-Ende-Test des Web-Modus

**Files:**
- Create: `test/image/e2e-gui.sh`
- Modify: `Makefile` (Ziel `e2e-gui`)

**Interfaces:** `test/image/e2e-gui.sh <iso>` startet QEMU (UEFI, `-device virtio-gpu-pci`, `hostfwd=tcp::18080-:8080`, `-serial file:$WORK/gui.log`), wartet auf `Code: NNNNNN` im Log, prüft dann per `curl`: ohne Cookie `GET /api/state` → 401; `POST /api/unlock` mit falschem Code → 401/403, mit richtigem → 204; `GET /api/state` mit Cookie → JSON mit `targets`; `POST /api/validate` Schritt `hostname` mit `Foo_Bar` → Fehlerliste nicht leer; zweites Booten mit `betternas.remote=0` in der Kommandozeile: `GET /api/state` → 403; Boot mit `betternas.text` → im Log erscheint die Textoberfläche („Sprache“), `curl` auf `:18080` schlägt fehl. Skript endet mit „ALLE PRÜFUNGEN BESTANDEN“ oder Exit 1; Gerüst wie `test/image/e2e.sh` (Firmware, Beschleunigung, Zeitlimits).

- [ ] **Step 1:** Skript schreiben, mit dem ISO von Task 7 laufen lassen — `make e2e-gui ISO=dist/betternas-0.7.5+gui1-amd64.iso` → „ALLE PRÜFUNGEN BESTANDEN“ (unter Emulation mehrere Minuten).
- [ ] **Step 2:** Bei Fehlschlag Ursache im `gui.log` finden und beheben (nicht im Test lockern).
- [ ] **Step 3: Commit** — `git commit -m "test(image): Ende-zu-Ende-Test des grafischen Installers"`.

### Task 9: Echte Installation und Abnahme

**Files:** keine neuen; Ergebnisse im Design festhalten.

- [ ] **Step 1:** Auf echter Hardware oder KVM-VM mit Tastatur: Assistent komplett durchlaufen (Umlaute und Sonderzeichen im Passwort, Layoutwechsel `de` ↔ `us`, Auswahllisten per Tastatur), installieren, neu starten, Anmeldung in der Weboberfläche mit dem gesetzten Passwort. Erwartung: Anmeldung gelingt mit Umlaut-Passwort.
- [ ] **Step 2:** Zweiten Rechner im LAN: `http://<IP>:8080` zeigt die Codeeingabe; mit Code lässt sich der Assistent bedienen; Reload im laufenden Install zeigt den Fortschritt (Review Focus 4).
- [ ] **Step 3:** Ergebnis und offene Funde im Design (Abschnitt „Prototyp-ISO“) nachtragen; Entwurf von „Entwurf“ auf „umgesetzt“ setzen; Commit `docs: Abnahme des grafischen Installers`.

---

## Self-Review

- **Spec-Abdeckung:** API/Einbettung (T1, T3), Zugriffsschutz und `betternas.remote=0` (T2, T6, T8), Seite im BetterNAS-Design ohne Animation (T4, T5), Live-Image mit `cage`/`cog`/`seatd`/Mesa/Schriften (T7), Rückfall auf Text (T6, T8), Tastatur-Neustart von `cage` (T6), `cog`-Sandbox mit eigenem Benutzer (T7), Teststrategie Go/Vitest/E2E (T1–T8), echte Tastatur (T9). Offener Punkt 3 des Entwurfs (Port 8080 frei) wird in T8 praktisch geprüft.
- **Typen:** `Deps`, `Access`, `Routes`, `Site`, `ProgressMsg`, `State` heißen in allen Tasks gleich; Schritt-Namen der Validierung (`language`, `keymap`, `timezone`, `layout`, `hostname`, `network`, `admin`) in T1 und T4 identisch.
- **Review Focus:** Punkte 1–5 haben je einen benannten Test (T1, T2, T4, T5).
- **Lücke bewusst offen:** Mehrsprachigkeit der Fehlermeldungen kommt vom Server nur auf Deutsch (`FieldError.Message`); die Seite zeigt sie unverändert. Anpassung wäre eine eigene Änderung an `internal/installer`.
