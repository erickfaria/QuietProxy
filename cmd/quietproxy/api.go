package main

import (
	"encoding/json"
	"net/http"
)

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}

func jsonError(w http.ResponseWriter, code int, reason string) {
	writeJSON(w, code, map[string]string{"error": reason})
}

// Authentication and CrossOriginProtection run before dispatch.
func serveAPI(w http.ResponseWriter, r *http.Request, g *gate) {
	var method string
	switch r.URL.Path {
	case "/healthz", "/api/v1/status":
		method = http.MethodGet
	case "/api/v1/pause", "/api/v1/resume":
		method = http.MethodPost
	default:
		jsonError(w, 404, "not_found")
		return
	}
	if r.Method != method {
		w.Header().Set("Allow", method)
		jsonError(w, 405, "method_not_allowed")
		return
	}
	if r.URL.Path == "/healthz" {
		writeJSON(w, 200, map[string]string{"status": "ok"})
		return
	}
	if method == http.MethodPost {
		// A browser cannot add this header in a form or without a CORS preflight
		// from another origin. We never grant CORS permission.
		if r.Header.Get("X-QuietProxy-Control") != "1" {
			jsonError(w, 403, "control_header_required")
			return
		}
		g.set(r.URL.Path == "/api/v1/resume")
	}
	state := "paused"
	if g.enabled() {
		state = "active"
	}
	writeJSON(w, 200, map[string]string{"state": state})
}
