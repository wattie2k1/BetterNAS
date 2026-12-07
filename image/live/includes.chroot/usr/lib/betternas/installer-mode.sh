#!/bin/sh
# Moduswahl des Live-Installers; wird von installer-session.sh eingelesen (und getestet).

# choose_mode gibt "gui" aus, wenn Grafik möglich ist, sonst "text".
# Text bei: Kernel-Parameter betternas.text, keinem DRM-Gerät (/dev/dri/card*) oder fehlendem cage/cog.
choose_mode() {
	cmdline="${CMDLINE_FILE:-/proc/cmdline}"
	dri="${DRI_DIR:-/dev/dri}"
	if grep -qw 'betternas.text' "$cmdline" 2>/dev/null; then
		echo text
		return 0
	fi
	# Das DRM-Gerät kann nach dem Start der Sitzung erscheinen (langsame Maschinen): bis DRI_WAIT s warten.
	waited=0
	set -- "$dri"/card*
	while [ ! -e "$1" ] && [ "$waited" -lt "${DRI_WAIT:-20}" ]; do
		sleep 1
		waited=$((waited + 1))
		set -- "$dri"/card*
	done
	if [ ! -e "$1" ]; then
		echo text
		return 0
	fi
	if ! command -v cage >/dev/null 2>&1 || ! command -v cog >/dev/null 2>&1; then
		echo text
		return 0
	fi
	echo gui
}

# installing ist wahr, solange der Installer eine Installation ausführt (Marke wird vom Installer gesetzt).
installing() {
	[ -e "${INSTALLING_FILE:-/run/betternas/installing}" ]
}

# remote_flag gibt --no-remote aus, wenn der Zugriff aus dem Netz abgeschaltet ist (betternas.remote=0).
remote_flag() {
	cmdline="${CMDLINE_FILE:-/proc/cmdline}"
	if grep -qw 'betternas.remote=0' "$cmdline" 2>/dev/null; then
		echo --no-remote
	fi
}

# debug_flag gibt --debug aus, wenn betternas.debug gesetzt ist (Tests: Zugangscode zusätzlich auf /dev/console).
debug_flag() {
	cmdline="${CMDLINE_FILE:-/proc/cmdline}"
	if grep -qw 'betternas.debug' "$cmdline" 2>/dev/null; then
		echo --debug
	fi
}

# render_env gibt "WLR_RENDERER=pixman" aus, wenn keine Grafikkarte 3D beschleunigt (VM-Grafik, Framebuffer,
# Server-Chips). cage zeichnet dann direkt in Software statt über Mesa/llvmpipe; unter Emulation entstehen
# so keine schwarzen Blöcke. Unbekannte Treiber bleiben unverändert, sonst verlöre echte Hardware die GPU.
render_env() {
	drm="${DRM_SYS:-/sys/class/drm}"
	found=0
	for card in "$drm"/card[0-9]*; do
		case "${card##*/}" in *-*) continue ;; esac
		[ -e "$card/device/driver" ] || continue
		driver="$(readlink -f "$card/device/driver")"
		case "${driver##*/}" in
			virtio_gpu | virtio-pci)
				# Bit 0 der virtio-Features ist VIRTIO_GPU_F_VIRGL (3D über den Wirt).
				case "$(cat "$card/device/features" "$card"/device/virtio*/features 2>/dev/null)" in
					1*) return 0 ;;
				esac
				;;
			bochs-drm | qxl | cirrus | cirrus-qemu | simple-framebuffer | ast | mgag200 | hyperv_drm) ;;
			*) return 0 ;;
		esac
		found=1
	done
	if [ "$found" = 1 ]; then
		echo WLR_RENDERER=pixman
	fi
}
