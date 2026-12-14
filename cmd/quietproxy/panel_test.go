package main

import (
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func TestPanel(t *testing.T) {
	var g gate
	defer g.set(false)
	h := panel(&g, "test")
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
	if match == nil || !strings.Contains(page, "Inativo") {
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
