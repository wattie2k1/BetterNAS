package web

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"math/big"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	cookieName      = "bnas_inst"
	maxWrongCodes   = 3
	lockoutDuration = 30 * time.Second
	// maxWrongTotal begrenzt Fehlversuche über alle Adressen (IPv6 liefert einem Angreifer beliebig viele).
	maxWrongTotal = 10
)

// Access schützt die API: Verbindungen von der eigenen Maschine (die Kiosk-Sitzung) sind frei, aus dem Netz
// braucht man einen einmaligen Code, der nur auf dem Gerät angezeigt wird.
type Access struct {
	remote bool
	code   string
	token  string
	now    func() time.Time
	addrs  func() []string

	mu          sync.Mutex
	fails       map[string]*failState
	totalFails  int
	totalLocked time.Time
}

type failState struct {
	count  int
	locked time.Time
}

// NewAccess erzeugt Code und Sitzungs-Token; remote=false sperrt jeden Zugriff aus dem Netz.
func NewAccess(remote bool) *Access {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		panic(err)
	}
	tok := make([]byte, 24)
	if _, err := rand.Read(tok); err != nil {
		panic(err)
	}
	code := n.String()
	code = strings.Repeat("0", 6-len(code)) + code
	return &Access{remote: remote, code: code, token: hex.EncodeToString(tok), now: time.Now, fails: map[string]*failState{}}
}

// WithClock ersetzt die Uhr (Tests).
func (a *Access) WithClock(now func() time.Time) *Access { a.now = now; return a }

// WithAddresses setzt die Adressen, die dem Gerät selbst zusammen mit dem Code angezeigt werden.
func (a *Access) WithAddresses(f func() []string) *Access { a.addrs = f; return a }

// Code ist der sechsstellige Zugangscode dieses Prozesses.
func (a *Access) Code() string { return a.code }

func remoteHost(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (a *Access) unlocked(r *http.Request) bool {
	c, err := r.Cookie(cookieName)
	return err == nil && subtle.ConstantTimeCompare([]byte(c.Value), []byte(a.token)) == 1
}

// Middleware lässt die Seite (alles außer /api/) und Loopback frei und schützt /api/ vor Fremden.
func (a *Access) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := remoteHost(r)
		if isLoopback(host) && r.URL.Path == "/api/access" && r.Method == http.MethodGet {
			a.handleLocalAccess(w)
			return
		}
		if isLoopback(host) || !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		if !a.remote {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Zugriff aus dem Netz ist abgeschaltet"})
			return
		}
		switch {
		case r.URL.Path == "/api/access" && r.Method == http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]bool{"required": true, "unlocked": a.unlocked(r)})
		case r.URL.Path == "/api/unlock" && r.Method == http.MethodPost:
			a.handleUnlock(w, r, host)
		case a.unlocked(r):
			next.ServeHTTP(w, r)
		default:
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Code erforderlich"})
		}
	})
}

// handleLocalAccess antwortet der Kiosk-Sitzung: kein Code nötig, aber der Code für Fremde wird ihr angezeigt.
func (a *Access) handleLocalAccess(w http.ResponseWriter) {
	out := map[string]any{"required": false, "unlocked": true}
	if a.remote {
		out["code"] = a.code
		if a.addrs != nil {
			out["addresses"] = a.addrs()
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *Access) handleUnlock(w http.ResponseWriter, r *http.Request, host string) {
	var req struct {
		Code string `json:"code"`
	}
	if err := decode(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Ungültige Anfrage"})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if now := a.now(); now.Before(a.totalLocked) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Zu viele Versuche, bitte kurz warten"})
		return
	}
	st := a.fails[host]
	if st == nil {
		st = &failState{}
		a.fails[host] = st
	}
	if now := a.now(); now.Before(st.locked) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Zu viele Versuche, bitte kurz warten"})
		return
	} else if !st.locked.IsZero() {
		*st = failState{} // Sperre abgelaufen
	}
	if subtle.ConstantTimeCompare([]byte(req.Code), []byte(a.code)) != 1 {
		st.count++
		if a.totalFails++; a.totalFails >= maxWrongTotal {
			a.totalLocked = a.now().Add(lockoutDuration)
			a.totalFails = 0
			a.fails = map[string]*failState{} // die Adressliste wächst sonst mit jedem Angreifer-Host
		}
		if st.count >= maxWrongCodes {
			st.locked = a.now().Add(lockoutDuration)
		}
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Falscher Code"})
		return
	}
	*st = failState{}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: a.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	w.WriteHeader(http.StatusNoContent)
}
