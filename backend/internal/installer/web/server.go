// Package web ist die Weboberfläche des BetterNAS-Installers: eine kleine JSON/WebSocket-API
// über derselben Installationslogik wie die Textoberfläche (Paket tui).
package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/betternas/betternas/internal/installer"
)

// Deps sind die Abhängigkeiten des Servers (wie tui.Deps, dazu Version und Log).
type Deps struct {
	Targets     []installer.Target
	Interfaces  []string
	ApplyKeymap func(keymap string) error
	Timezones   func(string) bool
	Install     func(ctx context.Context, l installer.Layout, a installer.Answers, p installer.Progress) error
	Reboot      func() error
	LogPath     string
	Version     string
	// Log erhält Ereignisprotokoll des Servers (nie Antworten oder Passwörter); darf nil sein.
	Log io.Writer
	// RunningFile existiert, solange eine Installation läuft (installer-session.sh fällt dann nicht auf Text zurück); darf leer sein.
	RunningFile string
}

// ProgressMsg ist eine Nachricht von /api/progress.
type ProgressMsg struct {
	State   string `json:"state"` // idle, running, done, failed
	Step    string `json:"step"`
	Percent int    `json:"percent"`
	Error   string `json:"error,omitempty"`
}

// FieldError ist ein Eingabefehler für die Seite.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// draft ist der Stand des Assistenten (ohne Geheimnisse); er überlebt das Neuladen der Seite, etwa beim Neustart des Kiosks.
type draft struct {
	Step    int               `json:"step"`
	Answers installer.Answers `json:"answers"`
}

// Server liefert die API des Web-Installers.
type Server struct {
	d Deps

	mu    sync.Mutex
	cur   ProgressMsg
	draft *draft
	subs  map[chan ProgressMsg]struct{}
}

// New erzeugt den Server.
func New(d Deps) *Server {
	return &Server{d: d, cur: ProgressMsg{State: "idle"}, subs: map[chan ProgressMsg]struct{}{}}
}

// stepFields ordnet den Schritten der Seite die Felder der Validierung zu.
var stepFields = map[string][]string{
	"language": {"language"},
	"keymap":   {"keymap"},
	"timezone": {"timezone"},
	"layout":   {"rootSizeGiB"},
	"hostname": {"hostname"},
	"network":  {"net"},
	"admin":    {"adminUser", "adminPassword"},
}

// Handler liefert die Routen unter /api/ (ohne Zugriffsfilter und ohne Seite).
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/access", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"required": false, "unlocked": true}) // lokal: kein Code nötig
	})
	mux.HandleFunc("GET /api/state", s.handleState)
	mux.HandleFunc("PUT /api/draft", s.handleDraft)
	mux.HandleFunc("POST /api/validate", s.handleValidate)
	mux.HandleFunc("POST /api/keymap", s.handleKeymap)
	mux.HandleFunc("POST /api/install", s.handleInstall)
	mux.HandleFunc("GET /api/progress", s.handleProgress)
	mux.HandleFunc("POST /api/reboot", s.handleReboot)
	return mux
}

func (s *Server) logf(format string, args ...any) {
	if s.d.Log != nil {
		fmt.Fprintf(s.d.Log, format+"\n", args...)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func decode(r *http.Request, v any) error {
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(v)
}

func toFieldErrors(errs []installer.FieldError) []FieldError {
	out := make([]FieldError, 0, len(errs))
	for _, e := range errs {
		out = append(out, FieldError{e.Field, e.Message})
	}
	return out
}

type targetJSON struct {
	Device     string `json:"device"`
	Model      string `json:"model"`
	SizeBytes  uint64 `json:"sizeBytes"`
	Rotational bool   `json:"rotational"`
	HasData    bool   `json:"hasData"`
	Warning    string `json:"warning,omitempty"`
}

func (s *Server) handleState(w http.ResponseWriter, _ *http.Request) {
	targets := make([]targetJSON, 0, len(s.d.Targets))
	for _, t := range s.d.Targets {
		targets = append(targets, targetJSON{t.Device, t.Model, t.SizeBytes, t.Rotational, t.HasData, t.Warning})
	}
	// Standardantworten ohne Geheimnisse und ohne Bestätigung des Löschens.
	raw, _ := json.Marshal(installer.Defaults())
	defaults := map[string]any{}
	_ = json.Unmarshal(raw, &defaults)
	for _, k := range []string{"adminPassword", "confirmWipe", "adminSSHKey"} {
		delete(defaults, k)
	}
	s.mu.Lock()
	dr := s.draft
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"draft":          dr,
		"version":        s.d.Version,
		"targets":        targets,
		"interfaces":     s.d.Interfaces,
		"languages":      installer.Languages,
		"keymaps":        installer.Keymaps,
		"defaults":       defaults,
		"minRootSizeGiB": installer.MinRootSizeGiB,
	})
}

func (s *Server) handleDraft(w http.ResponseWriter, r *http.Request) {
	var d draft
	if err := decode(r, &d); err != nil || d.Step < 0 || d.Step > 20 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Ungültige Anfrage"})
		return
	}
	d.Answers.AdminPassword, d.Answers.ConfirmWipe, d.Answers.AdminSSHKey = "", "", ""
	s.mu.Lock()
	s.draft = &d
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleValidate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Step    string            `json:"step"`
		Answers installer.Answers `json:"answers"`
	}
	if err := decode(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Ungültige Anfrage"})
		return
	}
	fields, ok := stepFields[req.Step]
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Unbekannter Schritt"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"errors": toFieldErrors(req.Answers.ValidateFields(s.d.Timezones, fields...))})
}

func (s *Server) handleKeymap(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Keymap string `json:"keymap"`
	}
	if err := decode(r, &req); err != nil || !slices.Contains(installer.Keymaps, req.Keymap) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Unbekanntes Tastaturlayout"})
		return
	}
	if s.d.ApplyKeymap != nil {
		if err := s.d.ApplyKeymap(req.Keymap); err != nil {
			s.logf("Tastaturlayout %s konnte nicht gesetzt werden: %v", req.Keymap, err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Tastaturlayout konnte nicht gesetzt werden"})
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleInstall(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Answers installer.Answers `json:"answers"`
	}
	if err := decode(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Ungültige Anfrage"})
		return
	}
	a := req.Answers
	if errs := a.Validate(s.d.Timezones); len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "Ungültige Eingaben", "errors": toFieldErrors(errs)})
		return
	}
	if err := installer.CheckUnattended(a, s.d.Targets, s.d.Timezones); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	var target installer.Target
	for _, t := range s.d.Targets {
		if t.Device == a.TargetDevice {
			target = t
		}
	}
	layout, err := installer.PlanLayout(target, a)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}

	s.mu.Lock()
	if s.cur.State == "running" || s.cur.State == "done" {
		s.mu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Es läuft bereits eine Installation"})
		return
	}
	s.setLocked(ProgressMsg{State: "running"})
	s.mu.Unlock()
	s.setRunningFile(true)

	s.logf("Installation auf %s gestartet", a.TargetDevice)
	go s.run(layout, a)
	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) setRunningFile(on bool) {
	if s.d.RunningFile == "" {
		return
	}
	if on {
		_ = os.MkdirAll(filepath.Dir(s.d.RunningFile), 0o755)
		_ = os.WriteFile(s.d.RunningFile, nil, 0o644)
	} else {
		_ = os.Remove(s.d.RunningFile)
	}
}

func (s *Server) run(l installer.Layout, a installer.Answers) {
	defer s.setRunningFile(false)
	err := s.d.Install(context.Background(), l, a, func(step string, percent int) {
		s.mu.Lock()
		s.setLocked(ProgressMsg{State: "running", Step: step, Percent: percent})
		s.mu.Unlock()
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.logf("Installation fehlgeschlagen")
		s.setLocked(ProgressMsg{State: "failed", Step: s.cur.Step, Percent: s.cur.Percent, Error: err.Error()})
		return
	}
	s.logf("Installation abgeschlossen")
	s.setLocked(ProgressMsg{State: "done", Step: s.cur.Step, Percent: 100})
}

// setLocked setzt den Zustand und verteilt ihn; s.mu muss gehalten werden.
func (s *Server) setLocked(m ProgressMsg) {
	s.cur = m
	for ch := range s.subs {
		select {
		case ch <- m:
		default: // langsamer Client: verpasst Zwischenstände, bekommt aber den nächsten
		}
	}
}

func (s *Server) handleProgress(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer c.CloseNow()
	ctx := c.CloseRead(r.Context())

	ch := make(chan ProgressMsg, 64)
	s.mu.Lock()
	first := s.cur
	s.subs[ch] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.subs, ch)
		s.mu.Unlock()
	}()

	if err := wsjson.Write(ctx, c, first); err != nil {
		return
	}
	for {
		select {
		case m := <-ch:
			if err := wsjson.Write(ctx, c, m); err != nil {
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

func (s *Server) handleReboot(w http.ResponseWriter, _ *http.Request) {
	if s.d.Reboot == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err := s.d.Reboot(); err != nil {
		s.logf("Neustart fehlgeschlagen: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Neustart fehlgeschlagen"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
