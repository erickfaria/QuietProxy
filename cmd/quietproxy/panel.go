package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"html/template"
	"net/http"
)

//go:embed web/panel.html
var page string
var view = template.Must(template.New("panel").Parse(page))

type labels struct{ Title, On, Off, Enable, Disable, Note string }

var languages = map[string]labels{
	"en": {"Proxy forwarding", "On", "Off", "Resume forwarding", "Pause forwarding", "Only connections through this proxy are affected. Apps may still connect directly."},
	"pt": {"Encaminhamento do proxy", "Ativo", "Inativo", "Retomar encaminhamento", "Pausar encaminhamento", "A pausa só afeta as conexões que passam por este proxy. Os apps ainda podem se conectar diretamente."},
}

func panel(g *gate, password string) http.Handler {
	token := rand.Text()
	expected := sha256.Sum256([]byte(password))
	return http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; form-action 'self'; base-uri 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		user, pass, ok := r.BasicAuth()
		got := sha256.Sum256([]byte(pass))
		if !ok || user != "admin" || subtle.ConstantTimeCompare(expected[:], got[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="QuietProxy"`)
			http.Error(w, "Unauthorized", 401)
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
		switch r.Method {
		case "GET":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if err := view.Execute(w, struct {
				labels
				Lang, Token string
				Active      bool
			}{languages[lang], lang, token, g.enabled()}); err != nil {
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
			http.Redirect(w, r, "/?lang="+lang, 303)
		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "Method not allowed", 405)
		}
	}))
}
