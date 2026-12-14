package main

import (
	"net/http/httptest"
	"testing"
)

func TestAuthConfiguration(t *testing.T) {
	const valid = "abcdefghijklmnopqrstuvwxyz"
	for _, tc := range []struct {
		flag, user, pass string
		valid            bool
	}{
		{"", "owner", valid, true}, {"true", "owner", "short", false}, {"true", "owner", "", false},
		{"true", "", valid, false}, {"true", "bad:name", valid, false}, {"false", "", "", true}, {"no", "admin", valid, false},
	} {
		t.Setenv("ADMIN_AUTH_ENABLED", tc.flag)
		t.Setenv("ADMIN_USERNAME", tc.user)
		t.Setenv("ADMIN_PASSWORD", tc.pass)
		auth, err := readAuth()
		if (err == nil) != tc.valid {
			t.Fatalf("flag=%q user=%q err=%v", tc.flag, tc.user, err)
		}
		if err != nil {
			continue
		}
		req := httptest.NewRequest("GET", "/", nil)
		if auth.allows(req) != (tc.flag == "false") {
			t.Fatal("unexpected anonymous access")
		}
		req.SetBasicAuth(tc.user, tc.pass)
		if !auth.allows(req) {
			t.Fatal("configured credentials rejected")
		}
	}
}
