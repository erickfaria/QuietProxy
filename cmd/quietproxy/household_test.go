package main

import (
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestHousehold(t *testing.T) {
	t.Setenv("WIDGET_ORIGIN", "http://home.lan:3000")
	dir := t.TempDir()
	setup := func() *service {
		return &service{admin: "127.0.0.1:9090", chat: "127.0.0.1:5222", media: "127.0.0.1:7777", extra: "old:5223:7778", dir: dir, failures: make(chan error, 65), auth: adminAuth{disabled: true}, ids: []string{"main"}, profiles: map[string]*profile{"main": openProfile(dir, "main", new(gate), time.Now)}}
	}
	s := setup()
	defer s.stop()
	h := s.handler()
	call := func(method, path string, form url.Values, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if !s.auth.disabled {
			r.SetBasicAuth("alex", "local-example-password")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s: %d %.150s", path, w.Code, w.Body.String())
		}
		return w
	}
	token := func(w *httptest.ResponseRecorder) string {
		m := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindStringSubmatch(w.Body.String())
		if len(m) != 2 {
			t.Fatal("missing csrf token")
		}
		return m[1]
	}
	panel := call("GET", "/?lang=pt", nil, 200)
	if !strings.Contains(panel.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatal("panel embedded")
	}
	form := url.Values{"action": {"create"}, "name": {"María"}}
	call("POST", "/", form, 403)
	form.Set("csrf", token(panel))
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 20 {
			s.tick()
			s.list(s.profileIDs())
		}
	})
	w := call("POST", "/", form, 303)
	wg.Wait()
	if len(s.ids) != 2 {
		t.Fatal(s.ids)
	}
	id := s.ids[1]
	if id == "home2" || !strings.HasPrefix(w.Header().Get("Location"), "/profiles/"+id+"?") {
		t.Fatal("conflict or wrong redirect")
	}
	call("POST", "/", form, 400)
	p := s.get(id)
	c, state := p.snapshot()
	if c.Name != "María" || !c.Home || state.State != "paused" || state.Chat == "" || state.Media == "" {
		t.Fatal(state)
	}
	if err := p.hold(true, nil); err != nil || s.get("main").gate.enabled() {
		t.Fatal("profile isolation", err)
	}
	w = call("GET", "/widget", nil, 200)
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors http://home.lan:3000") || strings.Contains(w.Body.String(), "<form") || !strings.Contains(w.Body.String(), "María") {
		t.Fatal("widget")
	}
	call("POST", "/widget", form, 405)
	fresh := setup()
	pairs, err := fresh.startupPairs()
	if err != nil || len(pairs) != 3 || pairs[2].id != id || port(pairs[2].chat) != state.Chat {
		t.Fatal(pairs, err)
	}
	s.auth = credentials("owner", "admin")
	if err := manage(dir, s.auth, s.ids, []string{"set", "alex", id}, strings.NewReader("local-example-password")); err != nil {
		t.Fatal(err)
	}
	w = call("GET", "/widget", nil, 200)
	if strings.Contains(w.Body.String(), "/profiles/main") {
		t.Fatal("leaked main profile")
	}
	call("GET", "/widget/main", nil, 404)
	page := call("GET", "/", nil, 200)
	if strings.Contains(page.Body.String(), `value="create"`) {
		t.Fatal("unexpected admin UI")
	}
	form.Set("csrf", token(page))
	call("POST", "/", form, 403)
}

func TestWidgetOrigin(t *testing.T) {
	for _, v := range []string{"*", "https://*.local", "http://abc/", "https://user@abc", "http://host;", "null", "file:///tmp", "http://abc http://other"} {
		t.Setenv("WIDGET_ORIGIN", v)
		if _, err := frameOrigin(); err == nil {
			t.Fatal(v)
		}
	}
	t.Setenv("WIDGET_ORIGIN", "")
	if o, _ := frameOrigin(); o != "'none'" {
		t.Fatal(o)
	}
}
