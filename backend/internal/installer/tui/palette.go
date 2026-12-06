package tui

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// onLinuxConsole ist wahr auf der Linux-Textkonsole (tty1 des Live-Systems). Sie kennt nur
// 16 Farben, lässt aber deren RGB-Werte umprogrammieren – so bekommt der Installer die
// Farben der Weboberfläche und des Boot-Menüs.
func onLinuxConsole() bool { return os.Getenv("TERM") == "linux" }

// consolePalette belegt die 16 ANSI-Farben der Linux-Konsole neu (Index = ANSI-Farbnummer).
var consolePalette = [16]string{
	"080b18", // 0 Hintergrund (Wallpaper-Blau)
	"f87171", // 1 Rot
	"34d399", // 2 Grün
	"fbbf24", // 3 Gelb
	"6366f1", // 4 Indigo (Akzent)
	"e879f9", // 5 Magenta
	"22d3ee", // 6 Cyan
	"b4bddb", // 7 Normaltext
	"8791bd", // 8 gedämpfter Text
	"fb7185", // 9
	"4ade80", // 10
	"fde68a", // 11
	"2b3270", // 12 dunkles Indigo (Rahmen, Tastenfläche, Balkenspur)
	"f0abfc", // 13
	"67e8f9", // 14
	"f1f4ff", // 15 Überschriften
}

// ApplyConsolePalette setzt die BetterNAS-Farben auf der Linux-Konsole; anderswo passiert nichts.
func ApplyConsolePalette(w io.Writer) {
	if !onLinuxConsole() {
		return
	}
	var b strings.Builder
	for i, c := range consolePalette {
		fmt.Fprintf(&b, "\x1b]P%X%s", i, c)
	}
	_, _ = io.WriteString(w, b.String())
}

// ResetConsolePalette stellt die Standardfarben der Konsole wieder her.
func ResetConsolePalette(w io.Writer) {
	if onLinuxConsole() {
		_, _ = io.WriteString(w, "\x1b]R")
	}
}
