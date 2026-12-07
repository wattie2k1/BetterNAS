package web

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/betternas/betternas/internal/installer"
)

const testPassword = "s3cret-Pw!"

type fixture struct {
	s       *Server
	log     *bytes.Buffer
	mu      sync.Mutex
	calls   int
	keymaps []string
	release chan struct{} // blockiert Install, bis geschlossen
	steps   chan struct{} // Install meldet damit, dass es läuft
	err     error
}

func newFixture() *fixture {
	f := &fixture{log: &bytes.Buffer{}, release: make(chan struct{}), steps: make(chan struct{}, 4)}
	f.s = New(Deps{
		Targets:    []installer.Target{{Device: "/dev/vda", Model: "QEMU", SizeBytes: 64 << 30}},
		Interfaces: []string{"enp1s0"},
		ApplyKeymap: func(k string) error {
			f.mu.Lock()
			defer f.mu.Unlock()
			f.keymaps = append(f.keymaps, k)
			return nil
		},
		Timezones: func(tz string) bool { return tz == "Europe/Berlin" },
		Install: func(_ context.Context, _ installer.Layout, _ installer.Answers, p installer.Progress) error {
			f.mu.Lock()
			f.calls++
			f.mu.Unlock()
			p("Formatieren", 40)
			f.steps <- struct{}{}
			<-f.release
			return f.err
		},
		Reboot:  func() error { return nil },
		LogPath: "/tmp/x.log",
		Version: "9.9.9",
		Log:     f.log,
	})
	return f
}

func validAnswers() installer.Answers {
	a := installer.Defaults()
	a.TargetDevice = "/dev/vda"
	a.ConfirmWipe = "/dev/vda"
	a.Hostname = "nas"
	a.Net.Interface = "enp1s0"
	a.AdminUser = "andre"
	a.AdminPassword = testPassword
	return a
}

func do(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var r *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	} else {
		r = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, r)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestStateOmitsPassword(t *testing.T) {
	f := newFixture()
	rec := do(t, f.s.Handler(), "GET", "/api/state", nil)
	if rec.Code != 200 {
		t.Fatalf("Status %d", rec.Code)
	}
	var st map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	defaults := st["defaults"].(map[string]any)
	for _, k := range []string{"adminPassword", "confirmWipe", "adminSSHKey"} {
		if _, ok := defaults[k]; ok {
			t.Errorf("defaults enthält %s", k)
		}
	}
	if st["version"] != "9.9.9" || len(st["targets"].([]any)) != 1 || st["minRootSizeGiB"].(float64) != 16 {
		t.Errorf("unerwarteter Zustand: %v", st)
	}
}

func TestValidateStepReturnsFieldErrors(t *testing.T) {
	f := newFixture()
	a := validAnswers()
	a.Hostname = "Foo_Bar"
	rec := do(t, f.s.Handler(), "POST", "/api/validate", map[string]any{"step": "hostname", "answers": a})
	if rec.Code != 200 {
		t.Fatalf("Status %d: %s", rec.Code, rec.Body)
	}
	var out struct {
		Errors []struct{ Field, Message string }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Errors) != 1 || out.Errors[0].Field != "hostname" {
		t.Errorf("Fehler: %+v", out.Errors)
	}
	if rec := do(t, f.s.Handler(), "POST", "/api/validate", map[string]any{"step": "bogus", "answers": a}); rec.Code != 400 {
		t.Errorf("unbekannter Schritt: %d", rec.Code)
	}
}

func TestInstallRejectsInvalidAnswers(t *testing.T) {
	f := newFixture()
	if rec := do(t, f.s.Handler(), "POST", "/api/install", map[string]any{"answers": installer.Answers{}}); rec.Code != 422 {
		t.Errorf("leere Antworten: %d", rec.Code)
	}
	a := validAnswers()
	a.ConfirmWipe = ""
	if rec := do(t, f.s.Handler(), "POST", "/api/install", map[string]any{"answers": a}); rec.Code != 422 {
		t.Errorf("ohne confirmWipe: %d", rec.Code)
	}
	if f.calls != 0 {
		t.Errorf("Install wurde %d-mal aufgerufen", f.calls)
	}
}

func TestInstallRunsOnceAndRejectsSecond(t *testing.T) {
	f := newFixture()
	defer close(f.release)
	body := map[string]any{"answers": validAnswers()}
	if rec := do(t, f.s.Handler(), "POST", "/api/install", body); rec.Code != 202 {
		t.Fatalf("erster Start: %d %s", rec.Code, rec.Body)
	}
	<-f.steps
	if rec := do(t, f.s.Handler(), "POST", "/api/install", body); rec.Code != 409 {
		t.Errorf("zweiter Start: %d", rec.Code)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.calls != 1 {
		t.Errorf("Install %d-mal aufgerufen", f.calls)
	}
}

func readMsg(t *testing.T, c *websocket.Conn) ProgressMsg {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var m ProgressMsg
	if err := wsjson.Read(ctx, c, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func dial(t *testing.T, srv *httptest.Server) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/api/progress", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.CloseNow() })
	return c
}

func TestProgressReplaysCurrentState(t *testing.T) {
	f := newFixture()
	srv := httptest.NewServer(f.s.Handler())
	defer srv.Close()

	if m := readMsg(t, dial(t, srv)); m.State != "idle" {
		t.Errorf("vor dem Start: %+v", m)
	}
	do(t, f.s.Handler(), "POST", "/api/install", map[string]any{"answers": validAnswers()})
	<-f.steps
	late := dial(t, srv) // verbindet sich erst mitten in der Installation
	if m := readMsg(t, late); m.State != "running" || m.Step != "Formatieren" || m.Percent != 40 {
		t.Errorf("Wiedergabe: %+v", m)
	}
	close(f.release)
	for {
		m := readMsg(t, late)
		if m.State == "done" {
			break
		}
		if m.State == "failed" {
			t.Fatalf("unerwartet: %+v", m)
		}
	}
}

func TestProgressReportsFailure(t *testing.T) {
	f := newFixture()
	f.err = context.DeadlineExceeded
	srv := httptest.NewServer(f.s.Handler())
	defer srv.Close()
	c := dial(t, srv)
	readMsg(t, c) // idle
	do(t, f.s.Handler(), "POST", "/api/install", map[string]any{"answers": validAnswers()})
	<-f.steps
	close(f.release)
	for {
		m := readMsg(t, c)
		if m.State == "failed" {
			if m.Error == "" {
				t.Error("Fehlertext fehlt")
			}
			return
		}
	}
}

func TestPasswordNeverLogged(t *testing.T) {
	f := newFixture()
	srv := httptest.NewServer(f.s.Handler())
	defer srv.Close()
	c := dial(t, srv)
	var all strings.Builder
	st := do(t, f.s.Handler(), "GET", "/api/state", nil)
	all.WriteString(st.Body.String())
	do(t, f.s.Handler(), "POST", "/api/install", map[string]any{"answers": validAnswers()})
	<-f.steps
	close(f.release)
	for {
		m := readMsg(t, c)
		b, _ := json.Marshal(m)
		all.Write(b)
		if m.State == "done" {
			break
		}
	}
	if strings.Contains(all.String(), testPassword) || strings.Contains(f.log.String(), testPassword) {
		t.Error("Passwort in Antworten oder Log gefunden")
	}
	if f.log.Len() == 0 {
		t.Error("Log leer: der Test prüft nichts")
	}
}

func TestKeymapCallsApply(t *testing.T) {
	f := newFixture()
	if rec := do(t, f.s.Handler(), "POST", "/api/keymap", map[string]string{"keymap": "de-nodeadkeys"}); rec.Code != 204 {
		t.Fatalf("Status %d", rec.Code)
	}
	if len(f.keymaps) != 1 || f.keymaps[0] != "de-nodeadkeys" {
		t.Errorf("Keymaps: %v", f.keymaps)
	}
	if rec := do(t, f.s.Handler(), "POST", "/api/keymap", map[string]string{"keymap": "klingon"}); rec.Code != 400 {
		t.Errorf("unbekanntes Layout: %d", rec.Code)
	}
}

func TestAccessIsOpenLocally(t *testing.T) {
	rec := do(t, newFixture().s.Handler(), "GET", "/api/access", nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"required":false`) {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
}

func TestDraftSurvivesReloadWithoutSecrets(t *testing.T) {
	f := newFixture()
	a := validAnswers()
	a.Language = "en"
	rec := do(t, f.s.Handler(), "PUT", "/api/draft", map[string]any{"step": 2, "answers": a})
	if rec.Code != 204 {
		t.Fatalf("Status %d: %s", rec.Code, rec.Body)
	}
	st := do(t, f.s.Handler(), "GET", "/api/state", nil)
	var out struct {
		Draft *struct {
			Step    int
			Answers map[string]any
		}
	}
	if err := json.Unmarshal(st.Body.Bytes(), &out); err != nil || out.Draft == nil {
		t.Fatalf("kein Entwurf: %v %s", err, st.Body)
	}
	if out.Draft.Step != 2 || out.Draft.Answers["language"] != "en" {
		t.Errorf("Entwurf: %+v", out.Draft)
	}
	if strings.Contains(st.Body.String(), testPassword) {
		t.Error("Passwort im Zustand")
	}
	for _, k := range []string{"adminPassword", "confirmWipe", "adminSSHKey"} {
		if v, ok := out.Draft.Answers[k]; ok && v != "" {
			t.Errorf("Entwurf enthält %s", k)
		}
	}
}

func TestRunningFileExistsOnlyWhileInstalling(t *testing.T) {
	f := newFixture()
	marker := filepath.Join(t.TempDir(), "installing")
	f.s.d.RunningFile = marker
	do(t, f.s.Handler(), "POST", "/api/install", map[string]any{"answers": validAnswers()})
	<-f.steps
	if _, err := os.Stat(marker); err != nil {
		t.Errorf("Marker fehlt während der Installation: %v", err)
	}
	close(f.release)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(marker); err != nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("Marker bleibt nach der Installation")
}
