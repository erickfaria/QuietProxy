package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"
)

func TestArchive(t *testing.T) {
	dir := t.TempDir()
	p := openProfile(dir, "main", new(gate), time.Now)
	if err := p.hold(true, nil); err != nil {
		t.Fatal(err)
	}
	if err := manage(dir, adminAuth{}, []string{"main"}, []string{"set", "alex", "main"}, strings.NewReader("local-password-test")); err != nil {
		t.Fatal(err)
	}
	for _, accounts := range []bool{false, true} {
		var b bytes.Buffer
		if err := export(dir, accounts, &b); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(b.String(), "user-alex") != accounts || strings.Contains(b.String(), "local-password-test") {
			t.Fatal("credential leakage")
		}
		dst := t.TempDir()
		for _, bad := range []string{strings.Replace(b.String(), "profile-main", "../profile-main", 1), strings.Replace(b.String(), "true", "false", 1)} {
			if restore(dst, strings.NewReader(bad)) == nil {
				t.Fatal("invalid archive accepted")
			}
		}
		if err := restore(dst, bytes.NewReader(b.Bytes())); err != nil {
			t.Fatal(err)
		}
		if restore(dst, &b) == nil {
			t.Fatal("overwrite")
		}
		q := openProfile(dst, "main", new(gate), time.Now)
		q.tick()
		if !q.gate.enabled() {
			t.Fatal("state not restored")
		}
		info, err := os.Stat(q.path)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("permissions")
		}
	}
}
