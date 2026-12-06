package main

import (
	"os"
	"path/filepath"
	"testing"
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
