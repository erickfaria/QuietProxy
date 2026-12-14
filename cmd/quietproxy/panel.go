package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"html/template"
	"net/http"
	"slices"
	"strings"
)

//go:embed web/panel.html
var page string
var view = template.Must(template.New("panel").Parse(page))

func (s *service) handler() http.Handler {
	key := []byte(rand.Text())
	protection := http.NewCrossOriginProtection()
	origin, err := frameOrigin()
	if err != nil {
		origin = "'none'"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce := rand.Text()
		compact := r.URL.Path == "/widget" || strings.HasPrefix(r.URL.Path, "/widget/")
		frames := "'none'"
		if compact && r.Method == "GET" {
			frames = origin
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"'; style-src 'unsafe-inline'; frame-ancestors "+frames+"; form-action 'self'; base-uri 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		api := strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/healthz"
		if protection.Check(r) != nil {
			if api {
				jsonError(w, 403, "forbidden")
			} else {
				http.Error(w, "Forbidden", 403)
			}
			return
		}
		ids, code := s.access(r)
		if code != 0 {
			if code == 401 {
				w.Header().Set("WWW-Authenticate", `Basic realm="QuietProxy"`)
			}
			if api {
				jsonError(w, code, "unauthorized")
			} else {
				http.Error(w, http.StatusText(code), code)
			}
			return
		}
		if api {
			s.serveAPI(w, r, ids)
			return
		}
		id := ids[0]
		if compact && r.Method != "GET" {
			w.Header().Set("Allow", "GET")
			http.Error(w, "Method not allowed", 405)
			return
		}
		if compact {
			if r.URL.Path != "/widget" {
				id = strings.TrimPrefix(r.URL.Path, "/widget/")
				if !slices.Contains(ids, id) {
					http.NotFound(w, r)
					return
				}
				ids = []string{id}
			}
		} else if r.URL.Path != "/" {
			var ok bool
			id, ok = strings.CutPrefix(r.URL.Path, "/profiles/")
			if !ok || !slices.Contains(ids, id) {
				http.NotFound(w, r)
				return
			}
		}
		p := s.get(id)
		mac := hmac.New(sha256.New, key)
		user, _, _ := r.BasicAuth()
		mac.Write([]byte(id + "\x00" + user))
		token := hex.EncodeToString(mac.Sum(nil))
		lang := r.URL.Query().Get("lang")
		if _, ok := languages[lang]; !ok {
			lang = "en"
		}
		theme := r.URL.Query().Get("theme")
		if theme != "light" && theme != "dark" {
			theme = "auto"
		}
		switch r.Method {
		case "GET":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			c, state := p.snapshot()
			data := display{labels: languages[lang], Lang: lang, Token: token, Theme: theme, Nonce: nonce, Active: state.State == "active", Config: c, Status: state, Minutes: (state.Remaining + 59) / 60}
			data.householdLabels = homeText[lang]
			data.Admin = s.auth.allows(r)
			data.HostName = proxyHost(r.Host)
			data.LocalClock = c.format(state.Clock.Local()) + " " + zoneLabel(state.Clock.Local())
			data.Compact = compact
			if state.Next != nil {
				data.BoundaryMS = max(1, state.Next.UnixMilli()-p.now().UnixMilli())
			}
			data.Profiles = s.list(ids)
			if err := view.Execute(w, data); err != nil {
				return
			}
		case "POST":
			r.Body = http.MaxBytesReader(w, r.Body, 16384)
			if r.ParseForm() != nil || r.PostForm.Get("csrf") != token {
				http.Error(w, "Forbidden", 403)
				return
			}
			if r.PostForm.Get("action") == "create" {
				if !s.auth.allows(r) {
					http.Error(w, "Forbidden", 403)
					return
				}
				newID, err := s.create(r.PostForm.Get("name"))
				switch err {
				case nil:
					http.Redirect(w, r, "/profiles/"+newID+"?lang="+lang+"&theme="+theme+"#connection", 303)
				case unavailable:
					http.Error(w, languages[lang].Reasons["error"], 503)
				case noPair:
					http.Error(w, homeText[lang].Capacity, 409)
				default:
					http.Error(w, homeText[lang].CreateError, 400)
				}
				return
			}
			if err := p.form(r.PostForm); err != nil {
				if err == unavailable {
					http.Error(w, languages[lang].Reasons["error"], 503)
				} else {
					http.Error(w, languages[lang].Invalid, 400)
				}
				return
			}
			http.Redirect(w, r, r.URL.Path+"?lang="+lang+"&theme="+theme, 303)
		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "Method not allowed", 405)
		}
	})
}
