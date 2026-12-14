package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func TestLocalFormOrigins(t *testing.T) {
	var g gate
	defer g.set(false)
	h := panel(&g, credentials("admin", "test"))
	for _, base := range []string{"http://192.168.1.93:8095", "http://[fd00::93]:8095", "http://pi.home.arpa", "http://pi.tailnet.ts.net:8095", "https://quiet.home.arpa"} {
		t.Run(base, func(t *testing.T) {
			req := httptest.NewRequest("GET", base+"/", nil)
			req.SetBasicAuth("admin", "test")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			token := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindStringSubmatch(w.Body.String())
			if token == nil {
				t.Fatal("no form")
			}
			if w.Header().Get("Referrer-Policy") != "same-origin" {
				t.Error("POST must retain same-origin metadata")
			}
			for _, tc := range []struct {
				origin, site string
				want         int
			}{
				{"null", "", 403}, {"https://other.invalid", "", 403}, {base, "cross-site", 403},
				{base, "same-site", 403}, {"", "", 303}, {base, "", 303}, {base, "same-origin", 303},
			} {
				g.set(false)
				body := url.Values{"csrf": {token[1]}, "state": {"on"}}
				r := httptest.NewRequest("POST", base+"/", strings.NewReader(body.Encode()))
				r.SetBasicAuth("admin", "test")
				r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				if tc.origin != "" {
					r.Header.Set("Origin", tc.origin)
				}
				if tc.site != "" {
					r.Header.Set("Sec-Fetch-Site", tc.site)
				}
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if w.Code != tc.want || g.enabled() != (tc.want == 303) {
					t.Errorf("%q %q: %d %s", tc.origin, tc.site, w.Code, w.Body.String())
				}
			}
		})
	}
}

func TestBetaOneNullOrigin(t *testing.T) {
	r := httptest.NewRequest("POST", "http://192.168.1.93:8095/", nil)
	r.Header.Set("Origin", "null")
	if err := http.NewCrossOriginProtection().Check(r); err == nil || !strings.Contains(err.Error(), "Origin does not match Host") {
		t.Fatalf("unexpected result: %v", err)
	}
}

func TestAnonymousFormStillNeedsToken(t *testing.T) {
	var g gate
	defer g.set(false)
	h := panel(&g, adminAuth{disabled: true})
	for _, body := range []string{"state=on", "state=on&csrf=fake"} {
		r := httptest.NewRequest("POST", "http://pi.home.arpa/?csrf=fake", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 || g.enabled() || w.Header().Get("WWW-Authenticate") != "" {
			t.Fatal("unexpected anonymous form result")
		}
	}
}
