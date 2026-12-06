#!/bin/sh
# Ende-zu-Ende-Test des grafischen Installers: startet das Live-ISO in QEMU (virtio-gpu) und prüft
# Zugangscode, Zugriffsschutz, API, Bildschirmausgabe, Abschalten des Netzzugriffs und den Textmodus.
# Aufruf: test/image/e2e-gui.sh <iso>      (auf Linux mit KVM schnell, sonst emuliert und langsam)
# Braucht: qemu-system-x86_64, xorriso, curl, nc, python3 (nur für die Bildprüfung).
set -eu

ISO="${1:?ISO fehlt}"
SRC="$(cd "$(dirname "$0")/../.." && pwd)"
WORK="$SRC/build/e2e-gui"
PORT="${GUI_PORT:-18080}"
BOOT_TIMEOUT="${BOOT_TIMEOUT:-1800}"
BASE_APPEND="boot=live components locales=de_DE.UTF-8 keyboard-layouts=de console=tty0 console=ttyS0,115200 betternas.debug"

ACCEL="-accel tcg,thread=multi"
CPU="-cpu max"
if [ -w /dev/kvm ]; then ACCEL="-accel kvm"; CPU="-cpu host"; fi

rm -rf "$WORK"
mkdir -p "$WORK"
QPID=""
trap '[ -n "$QPID" ] && kill "$QPID" 2>/dev/null || true' EXIT

# Kernel und Initrd aus dem ISO holen, damit die Kernel-Kommandozeile je Lauf wählbar ist
first_in_iso() { xorriso -indev "$ISO" -find /live -name "$1" 2>/dev/null | head -1 | tr -d "'"; }
xorriso -osirrox on -indev "$ISO" -extract "$(first_in_iso 'vmlinuz*')" "$WORK/vmlinuz" >/dev/null 2>&1
xorriso -osirrox on -indev "$ISO" -extract "$(first_in_iso 'initrd.img*')" "$WORK/initrd" >/dev/null 2>&1
[ -s "$WORK/vmlinuz" ] && [ -s "$WORK/initrd" ] || { echo "[e2e-gui] FEHLER: Kernel oder Initrd nicht im ISO"; exit 1; }

fail=0
check() { # check <Name> <erwartet> <erhalten>
	if [ "$2" = "$3" ]; then echo "[e2e-gui] OK   $1"; else echo "[e2e-gui] FEHL $1 (erwartet $2, erhalten $3)"; fail=1; fi
}

wait_for() { # Datei Muster Timeout
	end=$(( $(date +%s) + $3 ))
	while [ "$(date +%s)" -lt "$end" ]; do
		grep -aq "$2" "$1" 2>/dev/null && return 0
		kill -0 "$QPID" 2>/dev/null || return 1
		sleep 5
	done
	return 1
}

boot() { # boot <Name> <zusätzliche Kernel-Parameter>
	NAME="$1"
	LOG="$WORK/$NAME.log"
	MON="$WORK/$NAME.mon"
	echo "[e2e-gui] Start: $NAME"
	# shellcheck disable=SC2086
	qemu-system-x86_64 $ACCEL $CPU -machine q35 -m 3072 -smp 4 -display none -no-reboot \
		-kernel "$WORK/vmlinuz" -initrd "$WORK/initrd" -append "$BASE_APPEND $2" \
		-drive file="$ISO",media=cdrom,readonly=on \
		-vga none -device virtio-gpu-pci \
		-serial "file:$LOG" -monitor "unix:$MON,server,nowait" \
		-nic "user,model=virtio-net-pci,hostfwd=tcp:127.0.0.1:$PORT-:8080" &
	QPID=$!
}
stop() { kill "$QPID" 2>/dev/null || true; wait "$QPID" 2>/dev/null || true; QPID=""; }

code_of() { grep -a 'Code: ' "$LOG" | tail -1 | sed 's/.*Code: *//' | tr -d '\r\n '; }
http() { curl -s -o /dev/null -w '%{http_code}' --max-time 20 "$@"; }

# --- 1. Standardstart: Grafik mit Code ---------------------------------------------------
boot default ""
wait_for "$LOG" "Code: [0-9]" "$BOOT_TIMEOUT" || { echo "[e2e-gui] FEHLER: kein Zugangscode im Log"; tail -20 "$LOG"; exit 1; }
CODE="$(code_of)"
URL="http://127.0.0.1:$PORT"
check "Seite ist ohne Code erreichbar" 200 "$(http "$URL/")"
check "API ohne Code gesperrt" 401 "$(http "$URL/api/state")"
check "falscher Code" 401 "$(http -X POST -H 'Content-Type: application/json' -d '{"code":"000000"}' "$URL/api/unlock")"
JAR="$WORK/cookies"
check "richtiger Code" 204 "$(http -c "$JAR" -X POST -H 'Content-Type: application/json' -d "{\"code\":\"$CODE\"}" "$URL/api/unlock")"
STATE="$(curl -s -b "$JAR" --max-time 20 "$URL/api/state")"
case "$STATE" in *'"targets"'*) check "API mit Cookie liefert den Zustand" ok ok ;; *) check "API mit Cookie liefert den Zustand" ok "$STATE" ;; esac
VAL="$(curl -s -b "$JAR" -X POST -H 'Content-Type: application/json' --max-time 20 \
	-d '{"step":"hostname","answers":{"hostname":"Foo_Bar"}}' "$URL/api/validate")"
case "$VAL" in *'"hostname"'*) check "Validierung meldet ungültigen Rechnernamen" ok ok ;; *) check "Validierung meldet ungültigen Rechnernamen" ok "$VAL" ;; esac

# Bildschirm: nach einiger Zeit zeigt der Kiosk die Seite (kein schwarzes Bild)
if command -v python3 >/dev/null 2>&1; then
	sleep 60
	echo "screendump $WORK/screen.ppm" | timeout 10 nc -U "$WORK/default.mon" >/dev/null 2>&1 || true
	sleep 2
	LIT="$(python3 -I - "$WORK/screen.ppm" <<'PY'
import sys
d = open(sys.argv[1], 'rb').read()
# P6 <w> <h> 255 <Daten>
parts = d.split(b'\n', 3)
body = parts[3]
lit = sum(1 for i in range(0, len(body), 3 * 97) if body[i] or body[i + 1] or body[i + 2])
sampled = len(range(0, len(body), 3 * 97))
print('lit' if sampled and lit / sampled > 0.5 else 'black')
PY
)"
	check "Kiosk zeigt Bild (nicht schwarz)" lit "$LIT"
	if grep -aq 'betternas-installer-kiosk.service: Failed' "$LOG"; then
		check "Kiosk läuft ohne Rückfall auf Text" ok "Rückfall"
		grep -a 'betternas-installer-kiosk' "$LOG" | tail -15
	else
		check "Kiosk läuft ohne Rückfall auf Text" ok ok
	fi
fi
stop

# --- 2. Netzzugriff abgeschaltet --------------------------------------------------------
boot noremote "betternas.remote=0"
wait_for "$LOG" "Weboberfläche: nur auf diesem Gerät" "$BOOT_TIMEOUT" || { echo "[e2e-gui] FEHLER: Start ohne Netzzugriff nicht erkannt"; tail -20 "$LOG"; exit 1; }
check "Zugriff aus dem Netz abgeschaltet (403)" 403 "$(http "http://127.0.0.1:$PORT/api/state")"
stop

# --- 3. Textmodus ------------------------------------------------------------------------
boot text "betternas.text"
wait_for "$LOG" "Started BetterNAS-Installer" "$BOOT_TIMEOUT" || { echo "[e2e-gui] FEHLER: Textinstaller nicht gestartet"; tail -20 "$LOG"; exit 1; }
sleep 20
if grep -aq 'Code: [0-9]' "$LOG"; then check "Textmodus startet keinen Web-Installer" ok "Code im Log"; else check "Textmodus startet keinen Web-Installer" ok ok; fi
check "Port im Textmodus geschlossen" 000 "$(http "http://127.0.0.1:$PORT/")"
stop

[ "$fail" = 0 ] && echo "[e2e-gui] ALLE PRÜFUNGEN BESTANDEN" || { echo "[e2e-gui] FEHLER"; exit 1; }
