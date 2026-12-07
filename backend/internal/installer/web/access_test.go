package web

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

type reached struct{ n int }

func (r *reached) ServeHTTP(w http.ResponseWriter, _ *http.Request) { r.n++; w.WriteHeader(200) }

func call(h http.Handler, remote, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = remote
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func unlock(h http.Handler, a *Access, code string) *httptest.ResponseRecorder {
	return call(h, "192.168.1.20:5000", "POST", "/api/unlock", `{"code":"`+code+`"}`)
}

func TestLoopbackNeedsNoCode(t *testing.T) {
	next := &reached{}
	h := NewAccess(true).Middleware(next)
	for _, addr := range []string{"127.0.0.1:5000", "[::1]:5000"} {
		if rec := call(h, addr, "POST", "/api/install", "{}"); rec.Code != 200 {
			t.Errorf("%s: %d", addr, rec.Code)
		}
	}
	if next.n != 2 {
		t.Errorf("next %d-mal erreicht", next.n)
	}
}

func TestRemoteWithoutCodeIsRejected(t *testing.T) {
	next := &reached{}
	h := NewAccess(true).Middleware(next)
	for _, p := range []string{"/api/install", "/api/reboot", "/api/progress", "/api/state"} {
		if rec := call(h, "192.168.1.20:5000", "POST", p, "{}"); rec.Code != 401 {
			t.Errorf("%s: %d", p, rec.Code)
		}
	}
	if next.n != 0 {
		t.Errorf("API %d-mal erreicht", next.n)
	}
	if rec := call(h, "192.168.1.20:5000", "GET", "/", ""); rec.Code != 200 || next.n != 1 {
		t.Errorf("Seite nicht frei: %d", rec.Code)
	}
}

func TestUnlockWithCodeSetsCookie(t *testing.T) {
	a := NewAccess(true)
	next := &reached{}
	h := a.Middleware(next)
	rec := unlock(h, a, a.Code())
	if rec.Code != 204 {
		t.Fatalf("unlock: %d", rec.Code)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "bnas_inst" || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("Cookie: %+v", cookies)
	}
	if rec := call(h, "192.168.1.20:5000", "GET", "/api/state", "", cookies[0]); rec.Code != 200 {
		t.Errorf("mit Cookie: %d", rec.Code)
	}
	other := NewAccess(true).Middleware(&reached{})
	if rec := call(other, "192.168.1.20:5000", "GET", "/api/state", "", cookies[0]); rec.Code != 401 {
		t.Errorf("Cookie eines anderen Prozessstarts: %d", rec.Code)
	}
	if rec := unlock(h, a, "000000"); a.Code() != "000000" && rec.Code != 401 {
		t.Errorf("falscher Code: %d", rec.Code)
	}
}

func TestAccessEndpointReportsState(t *testing.T) {
	a := NewAccess(true)
	h := a.Middleware(&reached{})
	rec := call(h, "192.168.1.20:5000", "GET", "/api/access", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"required":true`) || !strings.Contains(rec.Body.String(), `"unlocked":false`) {
		t.Errorf("ohne Cookie: %d %s", rec.Code, rec.Body)
	}
	c := unlock(h, a, a.Code()).Result().Cookies()[0]
	rec = call(h, "192.168.1.20:5000", "GET", "/api/access", "", c)
	if !strings.Contains(rec.Body.String(), `"unlocked":true`) {
		t.Errorf("mit Cookie: %s", rec.Body)
	}
}

func TestLockoutAfterThreeWrongCodes(t *testing.T) {
	now := time.Unix(1000, 0)
	a := NewAccess(true).WithClock(func() time.Time { return now })
	h := a.Middleware(&reached{})
	wrong := "000000"
	if a.Code() == wrong {
		wrong = "111111"
	}
	for i := 0; i < 3; i++ {
		if rec := unlock(h, a, wrong); rec.Code != 401 {
			t.Fatalf("Fehlversuch %d: %d", i+1, rec.Code)
		}
	}
	if rec := unlock(h, a, a.Code()); rec.Code != 429 {
		t.Errorf("während der Sperre: %d", rec.Code)
	}
	now = now.Add(31 * time.Second)
	if rec := unlock(h, a, a.Code()); rec.Code != 204 {
		t.Errorf("nach der Sperre: %d", rec.Code)
	}
}

func TestRemoteDisabled(t *testing.T) {
	a := NewAccess(false)
	next := &reached{}
	h := a.Middleware(next)
	for _, p := range []string{"/api/state", "/api/unlock", "/api/access"} {
		if rec := call(h, "192.168.1.20:5000", "POST", p, `{"code":"`+a.Code()+`"}`); rec.Code != 403 {
			t.Errorf("%s: %d", p, rec.Code)
		}
	}
	if rec := call(h, "127.0.0.1:1", "GET", "/api/state", ""); rec.Code != 200 {
		t.Errorf("Loopback bei abgeschaltetem Netzzugriff: %d", rec.Code)
	}
}

func TestCodeFormat(t *testing.T) {
	a := NewAccess(true)
	if !regexp.MustCompile(`^[0-9]{6}$`).MatchString(a.Code()) || a.Code() != a.Code() {
		t.Errorf("Code: %q", a.Code())
	}
}

func TestLoopbackAccessShowsCodeAndAddresses(t *testing.T) {
	a := NewAccess(true).WithAddresses(func() []string { return []string{"http://192.168.1.5:8080"} })
	h := a.Middleware(&reached{})
	rec := call(h, "127.0.0.1:5000", "GET", "/api/access", "")
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `"code":"`+a.Code()+`"`) || !strings.Contains(body, "192.168.1.5:8080") {
		t.Errorf("%d %s", rec.Code, body)
	}
	// Aus dem Netz darf der Code nie erscheinen.
	rec = call(h, "192.168.1.20:5000", "GET", "/api/access", "")
	if strings.Contains(rec.Body.String(), a.Code()) {
		t.Errorf("Code im Netz sichtbar: %s", rec.Body)
	}
}

func TestLoopbackAccessWithoutRemoteHasNoCode(t *testing.T) {
	a := NewAccess(false)
	rec := call(a.Middleware(&reached{}), "127.0.0.1:5000", "GET", "/api/access", "")
	if strings.Contains(rec.Body.String(), `"code"`) {
		t.Errorf("Code trotz --no-remote: %s", rec.Body)
	}
}

func TestManyAddressesShareOneGlobalLimit(t *testing.T) {
	now := time.Unix(1000, 0)
	a := NewAccess(true).WithClock(func() time.Time { return now })
	h := a.Middleware(&reached{})
	wrong := "000000"
	if a.Code() == wrong {
		wrong = "000001"
	}
	locked := 0
	for i := 0; i < 40; i++ { // jedes Mal eine andere Adresse
		rec := call(h, "[2001:db8::"+strconv.Itoa(i+1)+"]:5000", "POST", "/api/unlock", `{"code":"`+wrong+`"}`)
		if rec.Code == 429 {
			locked++
		}
	}
	if locked == 0 {
		t.Fatal("kein globales Limit: 40 Fehlversuche von 40 Adressen")
	}
	// Auch der richtige Code wird in der Sperre abgewiesen, danach geht es wieder.
	if rec := call(h, "[2001:db8::99]:5000", "POST", "/api/unlock", `{"code":"`+a.Code()+`"}`); rec.Code != 429 {
		t.Errorf("richtiger Code in der Sperre: %d", rec.Code)
	}
	now = now.Add(lockoutDuration + time.Second)
	if rec := call(h, "[2001:db8::99]:5000", "POST", "/api/unlock", `{"code":"`+a.Code()+`"}`); rec.Code != 204 {
		t.Errorf("nach Ablauf: %d", rec.Code)
	}
}
