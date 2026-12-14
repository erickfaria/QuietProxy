package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"os"
	"strings"
)

type adminAuth struct {
	disabled bool
	username string
	digest   [sha256.Size]byte
}

func readAuth() (adminAuth, error) {
	switch os.Getenv("ADMIN_AUTH_ENABLED") {
	case "false":
		return adminAuth{disabled: true}, nil
	case "", "true":
	default:
		return adminAuth{}, errors.New("ADMIN_AUTH_ENABLED must be true or false")
	}
	user, set := os.LookupEnv("ADMIN_USERNAME")
	if !set {
		user = "admin"
	}
	if strings.TrimSpace(user) == "" || strings.ContainsAny(user, ":\r\n") {
		return adminAuth{}, errors.New("ADMIN_USERNAME must be nonempty and contain no colon or line break")
	}
	pass := strings.TrimSpace(os.Getenv("ADMIN_PASSWORD"))
	if len(pass) < 24 {
		return adminAuth{}, errors.New("ADMIN_PASSWORD requires at least 24 random characters")
	}
	return credentials(user, pass), nil
}

func credentials(user, pass string) adminAuth {
	return adminAuth{username: user, digest: sha256.Sum256([]byte(pass))}
}

func (a adminAuth) allows(r *http.Request) bool {
	if a.disabled {
		return true
	}
	user, pass, ok := r.BasicAuth()
	got := sha256.Sum256([]byte(pass))
	return ok && user == a.username && subtle.ConstantTimeCompare(a.digest[:], got[:]) == 1
}
