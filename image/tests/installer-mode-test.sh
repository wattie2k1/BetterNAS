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
	got="$(CMDLINE_FILE="$T/cmdline" DRI_DIR="$dri" PATH="$pathdir:/usr/bin:/bin" sh -c ". '$LIB'; choose_mode")"
	if [ "$got" = "$want" ]; then echo "OK   $name"; else echo "FAIL $name (erwartet $want, erhalten $got)"; fail=1; fi
}

check "Grafik bei card0 und beiden Programmen" gui "boot=live quiet" "$T/dri-with" "$T/bin"
check "betternas.text erzwingt Text" text "boot=live betternas.text" "$T/dri-with" "$T/bin"
check "ohne card0 Text" text "boot=live" "$T/dri-empty" "$T/bin"
check "ohne cog Text" text "boot=live" "$T/dri-with" "$T/bin-without-cog"
check "DRI-Ordner fehlt ganz" text "boot=live" "$T/gibtsnicht" "$T/bin"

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

exit $fail
