package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"
)

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}
func jsonError(w http.ResponseWriter, code int, reason string) {
	writeJSON(w, code, map[string]string{"error": reason})
}

func (p *profile) hold(allow bool, until *time.Time) error {
	return p.update(func(c *config) error {
		if until != nil && (!until.After(p.now()) || until.Year() > 9998) {
			return errors.New("invalid_time")
		}
		c.Override = &override{allow, until}
		return nil
	})
}
func clearHold(c *config) error { c.Override = nil; return nil }

func (s *service) list(ids []string) []status {
	result := make([]status, 0, len(ids))
	for _, id := range ids {
		_, state := s.profiles[id].snapshot()
		result = append(result, state)
	}
	return result
}

func (s *service) serveAPI(w http.ResponseWriter, r *http.Request, ids []string) {
	path := r.URL.Path
	action := strings.TrimPrefix(path, "/api/v1/")
	id := "main"
	scoped := strings.HasPrefix(action, "profiles/")
	if scoped {
		id, action, _ = strings.Cut(strings.TrimPrefix(action, "profiles/"), "/")
		if !slices.Contains(ids, id) {
			jsonError(w, 404, "not_found")
			return
		}
	}
	var methods []string
	switch {
	case path == "/healthz", path == "/api/v1/profiles", action == "status":
		methods = []string{"GET"}
	case action == "resume" || action == "pause":
		methods = []string{"POST"}
	case scoped && action == "override":
		methods = []string{"POST", "DELETE"}
	case scoped && action == "schedule":
		methods = []string{"GET", "PUT"}
	default:
		jsonError(w, 404, "not_found")
		return
	}
	if !slices.Contains(methods, r.Method) {
		w.Header().Set("Allow", strings.Join(methods, ", "))
		jsonError(w, 405, "method_not_allowed")
		return
	}
	if path == "/healthz" {
		writeJSON(w, 200, map[string]string{"status": "ok"})
		return
	}
	if action == "profiles" {
		writeJSON(w, 200, s.list(ids))
		return
	}
	if !slices.Contains(ids, id) {
		jsonError(w, 403, "forbidden")
		return
	}
	p := s.profiles[id]
	if r.Method != "GET" {
		if r.Header.Get("X-QuietProxy-Control") != "1" {
			jsonError(w, 403, "control_header_required")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		if err := p.command(action, r); err != nil {
			if errors.Is(err, unavailable) {
				jsonError(w, 503, err.Error())
			} else {
				jsonError(w, 400, err.Error())
			}
			return
		}
	}
	c, state := p.snapshot()
	if action == "schedule" {
		if state.Reason == "error" {
			jsonError(w, 503, unavailable.Error())
			return
		}
		writeJSON(w, 200, c.Schedule)
		return
	}
	if !scoped {
		writeJSON(w, 200, map[string]string{"state": state.State})
		return
	}
	writeJSON(w, 200, state)
}

func (p *profile) command(action string, r *http.Request) error {
	switch action {
	case "pause", "resume":
		return p.hold(action == "resume", nil)
	case "override":
		if r.Method == "DELETE" {
			return p.update(clearHold)
		}
		var req struct {
			Allow *bool      `json:"allow"`
			Until *time.Time `json:"until"`
		}
		if decode(r.Body, &req) != nil || req.Allow == nil || req.Until == nil {
			return errors.New("invalid_override")
		}
		return p.hold(*req.Allow, req.Until)
	case "schedule":
		var req struct {
			Enabled *bool    `json:"enabled"`
			Zone    string   `json:"timezone"`
			Days    []string `json:"days"`
		}
		if decode(r.Body, &req) != nil || req.Enabled == nil {
			return badSchedule
		}
		return p.update(func(c *config) error {
			if c.DateFormat == "" {
				c.DateFormat = "DD-MM-YYYY"
			}
			c.Schedule = schedule{*req.Enabled, req.Zone, req.Days}
			return nil
		})
	}
	return errors.New("invalid_action")
}
