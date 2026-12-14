package main

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestProfileForms(t *testing.T) {
	now := instant("2026-02-02T12:00:00Z")
	p := openProfile("", "main", new(gate), func() time.Time { return now })
	defer p.gate.set(false)
	err := p.form(url.Values{"action": {"schedule"}, "name": {"Casa"}, "zone": {"America/Sao_Paulo"}, "day": {"09:00-10:00", "", "", "", "", "", ""}, "enabled": {"on"}})
	if err != nil || !p.gate.enabled() {
		t.Fatal(err)
	}
	for _, v := range []string{"15", "30", "60", "120", "240", "480", "tomorrow", "custom"} {
		if err := p.form(url.Values{"period": {v}, "state": {"off"}, "end": {"2026-02-02T11:00"}}); err != nil {
			t.Fatal(v, err)
		}
		_, s := p.snapshot()
		if s.State != "paused" || s.Reason != "temporary" || s.Remaining <= 0 {
			t.Fatal(v, s)
		}
	}
	if err := p.form(url.Values{"action": {"cancel"}}); err != nil || !p.gate.enabled() {
		t.Fatal(err)
	}
	h := panel(p.gate, adminAuth{disabled: true})
	for _, lang := range []string{"en", "pt"} {
		for _, theme := range []string{"light", "dark", "auto"} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/profiles/main?lang="+lang+"&theme="+theme, nil))
			body := w.Body.String()
			l := languages[lang]
			for _, expected := range []string{l.On, l.Disable, l.Allowed, l.Weekly, l.Days[6], `data-theme="` + theme + `"`, "width=device-width", "@media", "</html>"} {
				if !strings.Contains(body, expected) {
					t.Fatal(expected)
				}
			}
			if strings.Count(body, `name="day"`) != 7 || strings.Contains(body, "ZgotmplZ") {
				t.Fatal("form rendering")
			}
		}
	}
}
