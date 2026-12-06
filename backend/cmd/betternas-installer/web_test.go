package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/betternas/betternas/internal/installer/web"
)

func TestPrintAccessShowsCodeOnlyWhenRemote(t *testing.T) {
	acc := web.NewAccess(true)
	var b bytes.Buffer
	printAccess(&b, 8080, acc, true)
	if !strings.Contains(b.String(), "Code: "+acc.Code()) {
		t.Errorf("Code fehlt: %q", b.String())
	}
	b.Reset()
	printAccess(&b, 8080, web.NewAccess(false), false)
	if strings.Contains(b.String(), "Code:") || !strings.Contains(b.String(), "127.0.0.1:8080") {
		t.Errorf("ohne Netzzugriff: %q", b.String())
	}
}
