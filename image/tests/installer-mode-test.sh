#!/bin/sh
# Test der Moduswahl des Live-Installers (installer-mode.sh): Grafik oder Text, Netzzugriff.
# Aufruf: sh image/tests/installer-mode-test.sh
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
LIB="$HERE/../live/includes.chroot/usr/lib/betternas/installer-mode.sh"
[ -f "$LIB" ] || { echo "FAIL installer-mode.sh fehlt"; exit 1; }
T="$(mktemp -d)"
trap 'rm -rf "$T"' EXIT
fail=0

mkdir -p "$T/bin" "$T/dri-with" "$T/dri-empty"
: > "$T/dri-with/card0"
printf '#!/bin/sh\n' > "$T/bin/cage"; printf '#!/bin/sh\n' > "$T/bin/cog"
chmod +x "$T/bin/cage" "$T/bin/cog"
mkdir -p "$T/bin-without-cog"; cp "$T/bin/cage" "$T/bin-without-cog/cage"

# check <Name> <erwartet> <Kommandozeile> <DRI-Ordner> <PATH-Ordner>
check() {
	name="$1"; want="$2"; cmdline="$3"; dri="$4"; pathdir="$5"
	printf '%s\n' "$cmdline" > "$T/cmdline"
	got="$(CMDLINE_FILE="$T/cmdline" DRI_DIR="$dri" DRI_WAIT=0 PATH="$pathdir:/usr/bin:/bin" sh -c ". '$LIB'; choose_mode")"
	if [ "$got" = "$want" ]; then echo "OK   $name"; else echo "FAIL $name (erwartet $want, erhalten $got)"; fail=1; fi
}

check "Grafik bei card0 und beiden Programmen" gui "boot=live quiet" "$T/dri-with" "$T/bin"
check "betternas.text erzwingt Text" text "boot=live betternas.text" "$T/dri-with" "$T/bin"
check "ohne card0 Text" text "boot=live" "$T/dri-empty" "$T/bin"
check "ohne cog Text" text "boot=live" "$T/dri-with" "$T/bin-without-cog"
check "DRI-Ordner fehlt ganz" text "boot=live" "$T/gibtsnicht" "$T/bin"

# Das Grafikgerät erscheint auf langsamen Maschinen (Emulation) erst nach dem Start der Sitzung.
mkdir -p "$T/dri-late"
printf '%s\n' "boot=live" > "$T/cmdline"
( sleep 1; : > "$T/dri-late/card0" ) &
got="$(CMDLINE_FILE="$T/cmdline" DRI_DIR="$T/dri-late" DRI_WAIT=10 PATH="$T/bin:/usr/bin:/bin" sh -c ". '$LIB'; choose_mode")"
if [ "$got" = gui ]; then echo "OK   wartet auf verspätetes card0"; else echo "FAIL wartet auf verspätetes card0 (erhalten $got)"; fail=1; fi
wait

# remote_flag <Name> <erwartet> <Kommandozeile>
flag() {
	printf '%s\n' "$3" > "$T/cmdline"
	got="$(CMDLINE_FILE="$T/cmdline" sh -c ". '$LIB'; remote_flag")"
	if [ "$got" = "$2" ]; then echo "OK   $1"; else echo "FAIL $1 (erwartet '$2', erhalten '$got')"; fail=1; fi
}
flag "betternas.remote=0 schaltet das Netz ab" "--no-remote" "boot=live betternas.remote=0"
flag "ohne Parameter bleibt das Netz an" "" "boot=live"
flag "betternas.remote=1 ist nicht abgeschaltet" "" "boot=live betternas.remote=1"

# debug_flag <Name> <erwartet> <Kommandozeile>
dflag() {
	printf '%s\n' "$3" > "$T/cmdline"
	got="$(CMDLINE_FILE="$T/cmdline" sh -c ". '$LIB'; debug_flag")"
	if [ "$got" = "$2" ]; then echo "OK   $1"; else echo "FAIL $1 (erwartet '$2', erhalten '$got')"; fail=1; fi
}
dflag "betternas.debug gibt --debug aus" "--debug" "boot=live betternas.debug"
dflag "ohne betternas.debug kein --debug" "" "boot=live"

# installing: wahr, solange der Installer die Marke /run/betternas/installing gesetzt hat
: > "$T/installing"
if INSTALLING_FILE="$T/installing" sh -c ". '$LIB'; installing"; then echo "OK   installing bei vorhandener Marke"; else echo "FAIL installing bei vorhandener Marke"; fail=1; fi
if INSTALLING_FILE="$T/gibtsnicht" sh -c ". '$LIB'; installing"; then echo "FAIL installing ohne Marke"; fail=1; else echo "OK   installing ohne Marke"; fi

# render_env: Software-Compositor (pixman) nur, wenn keine Grafikkarte 3D kann.
# card <Verzeichnis> <Name> <Treiber> [virtio-Features]
card() {
	mkdir -p "$1/$2/device" "$T/drivers/$3"
	ln -s "$T/drivers/$3" "$1/$2/device/driver"
	if [ -n "${4:-}" ]; then printf '%s\n' "$4" > "$1/$2/device/features"; fi
}
# renv <Name> <erwartet> <DRM-Ordner>
renv() {
	got="$(DRM_SYS="$3" sh -c ". '$LIB'; render_env")"
	if [ "$got" = "$2" ]; then echo "OK   $1"; else echo "FAIL $1 (erwartet '$2', erhalten '$got')"; fail=1; fi
}
card "$T/virtio2d" card0 virtio_gpu 0100
card "$T/virgl" card0 virtio_gpu 1100
card "$T/bochs" card0 bochs-drm
card "$T/intel" card0 i915
card "$T/mixed" card0 simple-framebuffer
card "$T/mixed" card1 amdgpu
mkdir -p "$T/bochs/card0-HDMI-A-1" "$T/nocard"
renv "virtio-gpu ohne 3D: pixman" "WLR_RENDERER=pixman" "$T/virtio2d"
renv "virtio-gpu mit virgl: unverändert" "" "$T/virgl"
renv "Standard-VGA (bochs): pixman, Anschlüsse zählen nicht" "WLR_RENDERER=pixman" "$T/bochs"
renv "Intel-Grafik: unverändert" "" "$T/intel"
renv "eine 3D-Karte genügt für unverändert" "" "$T/mixed"
renv "ohne Karte unverändert" "" "$T/nocard"

exit $fail
