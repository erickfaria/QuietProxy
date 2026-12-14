package main

import (
	"crypto/rand"
	_ "embed"
	"html/template"
	"net/http"
	"strings"
)

//go:embed web/panel.html
var page string
var view = template.Must(template.New("panel").Parse(page))

type labels struct {
	Title, On, Off, Enable, Disable, Note string
	Light, Dark, Auto, ThemeLabel         string
}

var languages = map[string]labels{
	"en": {
		Title: "Proxy forwarding", On: "Active", Off: "Paused", Enable: "Resume proxy", Disable: "Pause proxy",
		Note:  "Only traffic through this proxy is paused. Apps can still connect directly.",
		Light: "Light", Dark: "Dark", Auto: "System", ThemeLabel: "Theme",
	},
	"pt": {
		Title: "Encaminhamento do proxy", On: "Ativo", Off: "Pausado", Enable: "Retomar proxy", Disable: "Pausar proxy",
		Note:  "A pausa só afeta o tráfego pelo proxy. Os apps ainda podem se conectar diretamente.",
		Light: "Claro", Dark: "Escuro", Auto: "Sistema", ThemeLabel: "Tema",
	},
}

func panel(g *gate, auth adminAuth) http.Handler {
	token := rand.Text()
	protection := http.NewCrossOriginProtection()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; form-action 'self'; base-uri 'none'")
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
		if !auth.allows(r) {
			w.Header().Set("WWW-Authenticate", `Basic realm="QuietProxy"`)
			if api {
				jsonError(w, 401, "unauthorized")
			} else {
				http.Error(w, "Unauthorized", 401)
			}
			return
		}
		if api {
			serveAPI(w, r, g)
			return
		}
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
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
			if err := view.Execute(w, struct {
				labels
				Lang, Token, Theme string
				Active             bool
			}{languages[lang], lang, token, theme, g.enabled()}); err != nil {
				return
			}
		case "POST":
			r.Body = http.MaxBytesReader(w, r.Body, 1024)
			if r.ParseForm() != nil || r.PostForm.Get("csrf") != token {
				http.Error(w, "Forbidden", 403)
				return
			}
			state := r.PostForm.Get("state")
			if state != "on" && state != "off" {
				http.Error(w, "Invalid state", 400)
				return
			}
			g.set(state == "on")
			http.Redirect(w, r, "/?lang="+lang+"&theme="+theme, 303)
		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "Method not allowed", 405)
		}
	})
}
