package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func TestSiteServesIndexAndFallsBack(t *testing.T) {
	h := siteFrom(fstest.MapFS{
		"index.html":    {Data: []byte("<h1>Installer</h1>")},
		"assets/app.js": {Data: []byte("console.log(1)")},
	})
	if rec := get(h, "/"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Installer") {
		t.Errorf("/: %d %s", rec.Code, rec.Body)
	}
	if rec := get(h, "/assets/app.js"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "console.log") {
		t.Errorf("Datei: %d", rec.Code)
	}
	if rec := get(h, "/irgendwo/anders"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Installer") {
		t.Errorf("Rückfall auf index.html: %d", rec.Code)
	}
	if rec := get(h, "/api/gibtsnicht"); rec.Code != 404 {
		t.Errorf("/api/ darf nicht auf die Seite fallen: %d", rec.Code)
	}
}

func TestSiteWithoutBuildReturns503(t *testing.T) {
	rec := get(siteFrom(fstest.MapFS{".gitkeep": {}}), "/")
	if rec.Code != 503 || !strings.Contains(rec.Body.String(), "Seite nicht gebaut") {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
}

func TestRoutesProtectsAPIButNotSite(t *testing.T) {
	s := newFixture().s
	h := s.routes(NewAccess(true), siteFrom(fstest.MapFS{"index.html": {Data: []byte("ok")}}))
	remote := func(path string) int {
		req := httptest.NewRequest("GET", path, nil)
		req.RemoteAddr = "192.168.1.20:5000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if c := remote("/"); c != 200 {
		t.Errorf("Seite: %d", c)
	}
	if c := remote("/api/state"); c != 401 {
		t.Errorf("API ohne Code: %d", c)
	}
	req := httptest.NewRequest("GET", "/api/state", nil)
	req.RemoteAddr = "127.0.0.1:1"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("API lokal: %d", rec.Code)
	}
}
