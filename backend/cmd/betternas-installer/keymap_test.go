package main

import (
	"context"
	"os"
	"path/filepath"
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
