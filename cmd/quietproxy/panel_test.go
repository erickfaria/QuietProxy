package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestPanel(t *testing.T) {
	var g gate
	defer g.set(false)
	h := panel(&g, credentials("admin", "test"))
	request := func(method, password, token, state, origin string, want int) string {
		t.Helper()
		body := url.Values{"csrf": {token}, "state": {state}}.Encode()
		r := httptest.NewRequest(method, "http://localhost/?lang=pt", strings.NewReader(body))
		r.SetBasicAuth("admin", password)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("got %d want %d", w.Code, want)
		}
		return w.Body.String()
	}
	request("GET", "bad", "", "", "", 401)
	page := request("GET", "test", "", "", "", 200)
	match := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindStringSubmatch(page)
	if match == nil || !strings.Contains(page, "Conexões pausadas") {
		t.Fatal(page)
	}
	token := match[1]
	request("POST", "bad", token, "on", "", 401)
	request("POST", "test", "", "on", "", 403)
	request("POST", "test", token, "on", "https://other.invalid", 403)
	request("POST", "test", token, "invalid", "", 400)
	if g.enabled() {
		t.Fatal("unexpected activation")
	}
	request("POST", "test", token, "on", "http://localhost", 303)
	if !g.enabled() {
		t.Fatal("not enabled")
	}
	request("POST", "test", token, "off", "", 303)
	if g.enabled() {
		t.Fatal("not disabled")
	}
}

func TestPresentation(t *testing.T) {
	var g gate
	h := panel(&g, credentials("admin", "test"))
	for _, tc := range []struct{ query, lang, theme, action string }{
		{"lang=pt&theme=dark", "pt", "dark", "Permitir conexão"},
		{"lang=en&theme=light", "en", "light", "Allow connection"},
		{"lang=xx&theme=invalid", "en", "auto", "Allow connection"},
	} {
		path := "/?" + tc.query
		get := httptest.NewRequest("GET", path, nil)
		get.SetBasicAuth("admin", "test")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, get)
		page := w.Body.String()
		for _, want := range []string{`lang="` + tc.lang + `"`, `data-theme="` + tc.theme + `"`, tc.action} {
			if !strings.Contains(page, want) {
				t.Fatalf("%s missing %s", path, want)
			}
		}
		match := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindStringSubmatch(page)
		if match == nil {
			t.Fatal("missing token")
		}
		post := httptest.NewRequest("POST", path, strings.NewReader(url.Values{"csrf": {match[1]}, "state": {"off"}}.Encode()))
		post.SetBasicAuth("admin", "test")
		post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w = httptest.NewRecorder()
		h.ServeHTTP(w, post)
		if w.Code != 303 || w.Header().Get("Location") != "/?lang="+tc.lang+"&theme="+tc.theme {
			t.Fatal("lost presentation settings")
		}
	}
}

// Beta compatibility fixture.
func panel(g *gate, auth adminAuth) http.Handler {
	s := &service{ids: []string{"main"}, profiles: map[string]*profile{"main": openProfile("", "main", g, time.Now)}, auth: auth}
	return s.handler()
}
