package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/betternas/betternas/internal/sysexec"
)

func TestKeymapWritesXKBFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "run", "betternas", "xkb")
	for keymap, want := range map[string]string{
		"de-nodeadkeys": "XKB_DEFAULT_LAYOUT=de\nXKB_DEFAULT_VARIANT=nodeadkeys\n",
		"us":            "XKB_DEFAULT_LAYOUT=us\nXKB_DEFAULT_VARIANT=\n",
		"ch":            "XKB_DEFAULT_LAYOUT=ch\nXKB_DEFAULT_VARIANT=\n",
	} {
		if err := writeXKBFile(path, keymap); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != want {
			t.Errorf("%s: %q, %v", keymap, got, err)
		}
	}
}

func TestRestartKioskResetsStartLimitFirst(t *testing.T) {
	r := &sysexec.FakeRunner{}
	if err := restartKiosk(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"systemctl reset-failed betternas-installer-kiosk.service",
		"systemctl restart betternas-installer-kiosk.service",
	}
	if len(r.Calls) != 2 || r.Calls[0] != want[0] || r.Calls[1] != want[1] {
		t.Errorf("Aufrufe: %v", r.Calls)
	}
}

// Das Live-System hat keine Layoutdateien für "loadkeys de"; die Tabelle wird mit ckbcomp aus XKB erzeugt.
func TestConsoleKeymapIsCompiledFromXKB(t *testing.T) {
	r := &sysexec.FakeRunner{Responses: map[string]sysexec.Result{
		"ckbcomp -layout de -variant nodeadkeys": {Stdout: []byte("keymaps 0-127\n")},
	}}
	if err := consoleKeymap(context.Background(), r, "de-nodeadkeys"); err != nil {
		t.Fatal(err)
	}
	if len(r.Calls) != 2 || r.Calls[1] != "loadkeys -u -" || string(r.Stdins[1]) != "keymaps 0-127\n" {
		t.Errorf("Aufrufe: %v %q", r.Calls, r.Stdins)
	}
}

func TestKioskLayoutChangesEvenIfConsoleFails(t *testing.T) {
	r := &sysexec.FakeRunner{Responses: map[string]sysexec.Result{"ckbcomp": {ExitCode: 1}}}
	path := filepath.Join(t.TempDir(), "xkb")
	if err := kioskKeymap(context.Background(), r, io.Discard, path, "us"); err != nil {
		t.Fatalf("Konsolenfehler darf den Kiosk nicht aufhalten: %v", err)
	}
	if got, _ := os.ReadFile(path); !strings.Contains(string(got), "XKB_DEFAULT_LAYOUT=us") {
		t.Errorf("xkb: %q", got)
	}
	if last := r.Calls[len(r.Calls)-1]; last != "systemctl restart betternas-installer-kiosk.service" {
		t.Errorf("Kiosk nicht neu gestartet: %v", r.Calls)
	}
}
