package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/betternas/betternas/internal/installer"
	"github.com/betternas/betternas/internal/installer/web"
	"github.com/betternas/betternas/internal/version"
)

type webConfig struct {
	listen      string
	remote      bool
	targets     []installer.Target
	install     func(ctx context.Context, l installer.Layout, a installer.Answers, p installer.Progress) error
	applyKeymap func(string) error
	logPath     string
	logf        io.Writer
}

// runWeb stellt die Weboberfläche bereit und zeigt Adresse und Code auf der Konsole an.
func runWeb(c webConfig) int {
	acc := web.NewAccess(c.remote)
	srv := web.New(web.Deps{
		Targets: c.targets, Interfaces: interfaces(), ApplyKeymap: c.applyKeymap,
		Timezones: timezoneExists, Install: c.install, Reboot: reboot,
		LogPath: c.logPath, Version: version.Version, Log: c.logf,
	})
	ln, err := net.Listen("tcp", c.listen)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	printAccess(os.Stdout, ln.Addr().(*net.TCPAddr).Port, acc, c.remote)
	hs := &http.Server{Handler: srv.Routes(acc), ReadHeaderTimeout: 10 * time.Second}
	if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// printAccess schreibt die Adressen und den Code für die Konsole des Geräts (tty1).
func printAccess(w io.Writer, port int, acc *web.Access, remote bool) {
	fmt.Fprintf(w, "BetterNAS-Installer %s\n", version.Version)
	if !remote {
		fmt.Fprintf(w, "Weboberfläche: nur auf diesem Gerät (http://127.0.0.1:%d)\n", port)
		return
	}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil && !ipn.IP.IsLoopback() {
			fmt.Fprintf(w, "Weboberfläche: http://%s:%d\n", ipn.IP, port)
		}
	}
	fmt.Fprintf(w, "Code: %s\n", acc.Code())
}
