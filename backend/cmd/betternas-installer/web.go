package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/betternas/betternas/internal/installer"
	"github.com/betternas/betternas/internal/installer/web"
	"github.com/betternas/betternas/internal/version"
)

// xkbFile ist die Datei, aus der der Kiosk-Dienst das Tastaturlayout von cage liest.
const xkbFile = "/run/betternas/xkb"

// writeXKBFile schreibt Layout und Variante (XKB_DEFAULT_*) für cage nach path.
func writeXKBFile(path, keymap string) error {
	layout, variant := installer.Answers{Keymap: keymap}.XKB()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(fmt.Sprintf("XKB_DEFAULT_LAYOUT=%s\nXKB_DEFAULT_VARIANT=%s\n", layout, variant)), 0o644)
}

type webConfig struct {
	listen      string
	remote      bool
	targets     []installer.Target
	install     func(ctx context.Context, l installer.Layout, a installer.Answers, p installer.Progress) error
	applyKeymap func(string) error
	logPath     string
	logf        io.Writer
	debug       bool
}

// runWeb stellt die Weboberfläche bereit und zeigt Adresse und Code auf der Konsole an.
func runWeb(c webConfig) int {
	acc := web.NewAccess(c.remote)
	srv := web.New(web.Deps{
		Targets: c.targets, Interfaces: interfaces(), ApplyKeymap: c.applyKeymap,
		Timezones: timezoneExists, Install: c.install, Reboot: reboot,
		LogPath: c.logPath, Version: version.Version, Log: c.logf, RunningFile: runningFile,
	})
	ln, err := net.Listen("tcp", c.listen)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	port := ln.Addr().(*net.TCPAddr).Port
	acc.WithAddresses(func() []string { return accessURLs(port) })
	out := io.Writer(os.Stdout)
	if c.debug {
		if con, err := os.OpenFile("/dev/console", os.O_WRONLY, 0); err == nil {
			defer con.Close()
			out = io.MultiWriter(os.Stdout, con)
		}
	}
	printAccess(out, port, acc, c.remote)
	hs := &http.Server{Handler: srv.Routes(acc), ReadHeaderTimeout: 10 * time.Second}
	if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// runningFile existiert, solange eine Installation läuft (installer-session.sh fällt dann nicht auf Text zurück).
const runningFile = "/run/betternas/installing"

// accessURLs sind die Adressen, unter denen der Installer im Netz erreichbar ist.
func accessURLs(port int) []string {
	var out []string
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil && !ipn.IP.IsLoopback() {
			out = append(out, fmt.Sprintf("http://%s:%d", ipn.IP, port))
		}
	}
	return out
}

// printAccess schreibt die Adressen und den Code für die Konsole des Geräts (tty1).
func printAccess(w io.Writer, port int, acc *web.Access, remote bool) {
	fmt.Fprintf(w, "BetterNAS-Installer %s\n", version.Version)
	if !remote {
		fmt.Fprintf(w, "Weboberfläche: nur auf diesem Gerät (http://127.0.0.1:%d)\n", port)
		return
	}
	for _, u := range accessURLs(port) {
		fmt.Fprintf(w, "Weboberfläche: %s\n", u)
	}
	fmt.Fprintf(w, "Code: %s\n", acc.Code())
}
