package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAPI(t *testing.T) {
	for _, mode := range []string{"protected", "open"} {
		t.Run(mode, func(t *testing.T) {
			var g gate
			defer g.set(false)
			auth := credentials("owner", "test")
			auth.disabled = mode == "open"
			h := panel(&g, auth)
			call := func(method, path string, authorized, control bool, origin string, code int, want string) {
				t.Helper()
				r := httptest.NewRequest(method, "http://pi.local:8095"+path, nil)
				if authorized && !auth.disabled {
					r.SetBasicAuth("owner", "test")
				}
				if control {
					r.Header.Set("X-QuietProxy-Control", "1")
				}
				if origin != "" {
					r.Header.Set("Origin", origin)
				}
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if w.Code != code || w.Header().Get("Content-Type") != "application/json" || !json.Valid(w.Body.Bytes()) || !strings.Contains(w.Body.String(), want) {
					t.Fatalf("%s %s got %d %s", method, path, w.Code, w.Body.String())
				}
				if w.Header().Get("Access-Control-Allow-Origin") != "" {
					t.Fatal("unexpected CORS")
				}
			}
			const status = "/api/v1/status"
			const resume = "/api/v1/resume"
			const pause = "/api/v1/pause"
			if !auth.disabled {
				for _, path := range []string{status, resume, pause, "/healthz"} {
					call("POST", path, false, true, "", 401, "unauthorized")
				}
			}
			call("GET", "/healthz", true, false, "", 200, `"status":"ok"`)
			call("GET", resume, true, true, "", 405, "method_not_allowed")
			call("POST", resume, true, false, "", 403, "control_header_required")
			call("POST", resume, true, true, "https://evil.invalid", 403, "forbidden")
			call("OPTIONS", resume, true, false, "https://evil.invalid", 405, "method_not_allowed")
			call("GET", "/api/v1/unknown", true, false, "", 404, "not_found")
			call("GET", status, true, false, "", 200, `"state":"paused"`)
			for range 2 {
				call("POST", resume, true, true, "", 200, `"state":"active"`)
			}
			call("GET", pause, true, true, "", 405, "method_not_allowed")
			call("GET", status, true, false, "", 200, `"state":"active"`)
			for range 2 {
				call("POST", pause, true, true, "http://pi.local:8095", 200, `"state":"paused"`)
			}
		})
	}
}

func TestScopedAPI(t *testing.T) {
	now := instant("2026-01-05T11:00:00Z")
	s := service{dir: t.TempDir(), ids: []string{"main", "work"}, auth: credentials("owner", "test"), profiles: map[string]*profile{}}
	for _, id := range s.ids {
		s.profiles[id] = openProfile(s.dir, id, new(gate), func() time.Time { return now })
	}
	defer s.stop()
	const pass = "unique-account-test-password"
	if err := manage(s.dir, s.auth, s.ids, []string{"set", "alex", "work"}, strings.NewReader(pass)); err != nil {
		t.Fatal(err)
	}
	h := s.handler()
	call := func(method, path, body string, code int, want string) {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.SetBasicAuth("alex", pass)
		r.Header.Set("X-QuietProxy-Control", "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != code || !strings.Contains(w.Body.String(), want) {
			t.Fatalf("%s: %d %.200s", path, w.Code, w.Body.String())
		}
	}
	call("GET", "/profiles/main", "", 404, "")
	call("POST", "/api/v1/resume", "", 403, "")
	call("POST", "/api/v1/profiles/main/resume", "", 404, "")
	if s.profiles["main"].gate.enabled() {
		t.Fatal("scope violation")
	}
	call("GET", "/api/v1/profiles", "", 200, `"id":"work"`)
	const base = "/api/v1/profiles/work/"
	call("PUT", base+"schedule", `{"enabled":true,"timezone":"UTC","days":["09:00-12:00","","","","","",""]}`, 200, "09:00")
	call("GET", base+"status", "", 200, `"state":"active"`)
	call("POST", base+"override", `{"allow":false,"until":"2026-01-05T11:30:00Z"}`, 200, `"state":"paused"`)
	call("DELETE", base+"override", "", 200, `"reason":"schedule"`)
	now = now.Add(2 * time.Hour)
	s.tick()
	call("POST", base+"override", `{"allow":true,"until":"2026-01-05T14:00:00Z"}`, 200, `"state":"active"`)
	now = now.Add(time.Hour)
	s.tick()
	call("GET", base+"status", "", 200, `"state":"paused"`)
	call("PUT", base+"schedule", `{"enabled":false,"timezone":"UTC","days":[]}`, 400, "invalid_schedule")
}
