#!/bin/sh
# Startet den Installer auf tty1 und danach erneut, falls er beendet wird.
# Mit Grafik: Web-Installer plus Kiosk-Browser (betternas-installer-kiosk.service); ohne Grafik oder wenn
# der Kiosk nicht startet: Textoberfläche.
# shellcheck source=installer-mode.sh
. /usr/lib/betternas/installer-mode.sh

KIOSK=betternas-installer-kiosk.service

# run_gui kehrt zurück, wenn der Web-Installer endet oder der Kiosk dauerhaft ausfällt (dann gilt: Text).
run_gui() {
	# shellcheck disable=SC2046
	/usr/sbin/betternas-installer --web $(remote_flag) $(debug_flag) &
	web=$!
	mkdir -p /run/betternas
	render_env > /run/betternas/render
	echo "Grafik: $(cat /run/betternas/render 2>/dev/null || true)" > /dev/console 2>/dev/null
	systemctl start --no-block "$KIOSK"
	while kill -0 "$web" 2>/dev/null; do
		if systemctl is-failed --quiet "$KIOSK"; then
			if installing; then
				# Mitten in der Installation nie auf Text zurückfallen (der Installer würde beendet): Kiosk neu starten.
				systemctl reset-failed "$KIOSK" 2>/dev/null
				systemctl start --no-block "$KIOSK"
				sleep 5
				continue
			fi
			echo "Die grafische Oberfläche startet nicht, wechsle auf die Textoberfläche."
			journalctl -u "$KIOSK" -n 25 --no-pager 2>&1 | tee /dev/console
			kill "$web" 2>/dev/null
			wait "$web" 2>/dev/null
			systemctl stop "$KIOSK" 2>/dev/null
			return 1
		fi
		sleep 2
	done
	wait "$web"
	return 0
}

while true; do
	if [ "$(choose_mode)" = gui ] && run_gui; then
		:
	else
		/usr/sbin/betternas-installer
	fi
	echo
	echo "Der Installer wurde beendet. Enter startet ihn erneut (Alt+F2: Konsole)."
	read -r _
done
