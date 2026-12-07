#!/bin/sh
# Statische Prüfung des Kiosk-Dienstes und der Pakete für den grafischen Installer.
# Aufruf: sh image/tests/kiosk-unit-test.sh
set -u
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
INC="$ROOT/live/includes.chroot"
UNIT="$INC/etc/systemd/system/betternas-installer-kiosk.service"
LIST="$ROOT/packages/live-gui.list"
fail=0

ok() { echo "OK   $1"; }
bad() { echo "FAIL $1"; fail=1; }
has() { # has <Name> <Muster> <Datei>
	if grep -Eq -- "$2" "$3" 2>/dev/null; then ok "$1"; else bad "$1"; fi
}
hasnt() {
	if grep -Eq -- "$2" "$3" 2>/dev/null; then bad "$1"; else ok "$1"; fi
}

[ -f "$UNIT" ] || { bad "Kiosk-Dienst fehlt"; exit 1; }
has "läuft als bnas-kiosk" '^User=bnas-kiosk$' "$UNIT"
hasnt "Sandbox von cog bleibt an" 'DISABLE_SANDBOX' "$UNIT"
has "Neustart bei Fehler" '^Restart=on-failure$' "$UNIT"
has "nach drei Fehlstarts in 30 s Schluss" '^StartLimitBurst=3$' "$UNIT"
has "Intervall 30 s" '^StartLimitIntervalSec=30$' "$UNIT"
has "Layout aus /run/betternas/xkb" '^EnvironmentFile=-/run/betternas/xkb$' "$UNIT"
has "Renderer aus /run/betternas/render" '^EnvironmentFile=-/run/betternas/render$' "$UNIT"
has "Sitzung schreibt die Renderer-Datei" 'render_env > /run/betternas/render' "$INC/usr/lib/betternas/installer-session.sh"
has "cage startet cog auf den Installer" '^ExecStart=/usr/bin/cage -- /usr/bin/cog http://127\.0\.0\.1:8080/$' "$UNIT"
has "seatd als Sitzverwaltung" '^LIBSEAT_BACKEND=seatd|^Environment=LIBSEAT_BACKEND=seatd$' "$UNIT"
has "wartet auf live-config (Benutzerdatenbank)" '^After=.*live-config\.service' "$UNIT"
hasnt "keine Gruppe seat (gibt es unter Debian nicht, Status 216/GROUP)" '^SupplementaryGroups=.*\bseat\b' "$UNIT"
has "Standardlayout de, wie im Assistenten vorausgewählt" '^Environment=XKB_DEFAULT_LAYOUT=de$' "$UNIT"
has "tty7" '^TTYPath=/dev/tty7$' "$UNIT"
[ ! -e "$INC/etc/systemd/system/multi-user.target.wants/betternas-installer-kiosk.service" ] && ok "Kiosk startet nicht von selbst (nur über installer-session.sh)" || bad "Kiosk ist beim Boot aktiviert"

for p in cage cog seatd libgl1-mesa-dri xkb-data fonts-dejavu-core; do
	has "Paket $p" "^$p\$" "$LIST"
done
hasnt "kein busybox mehr (die Seite liefert der Installer)" '^busybox$' "$LIST"

for f in "$INC/usr/share/betternas/spike" "$INC/etc/systemd/system/betternas-spike-gui.service" "$INC/etc/systemd/system/multi-user.target.wants/betternas-spike-gui.service"; do
	[ ! -e "$f" ] && ok "Prototyp-Datei entfernt: ${f#"$INC"/}" || bad "Prototyp-Datei vorhanden: ${f#"$INC"/}"
done
[ -f "$ROOT/live/hooks/0910-kiosk-user.hook.chroot" ] && ok "Hook für den Kiosk-Benutzer" || bad "Hook für den Kiosk-Benutzer fehlt"
has "Installer ohne fixierten Seitenhintergrund (bremst das Software-Rendering)" 'background-attachment: scroll' "$ROOT/../frontend/src/installer/installer.css"
exit $fail
