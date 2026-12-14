package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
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
