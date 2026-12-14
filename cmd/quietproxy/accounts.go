package main

import (
	"bytes"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var validID = regexp.MustCompile("^[a-z][a-z0-9_-]{0,31}$")

type account struct {
	Salt     string
	Hash     []byte
	Profiles []string
}

func (a account) verify(pass string) bool {
	key, err := derive(a.Salt, pass)
	return err == nil && subtle.ConstantTimeCompare(a.Hash, key) == 1
}
func derive(salt, pass string) ([]byte, error) {
	return pbkdf2.Key(sha256.New, pass, []byte(salt), 600000, 32)
}
func accountPath(dir, user string) string { return filepath.Join(dir, "user-"+user+".json") }

// The local CLI is the only writer. Passwords are read from stdin, never argv.
func manage(dir string, admin adminAuth, ids []string, args []string, input io.Reader) error {
	if len(args) < 2 || !validID.MatchString(args[1]) || args[1] == admin.username || admin.disabled {
		return errors.New("invalid account or authentication disabled")
	}
	path := accountPath(dir, args[1])
	if len(args) == 2 && args[0] == "delete" {
		return os.Remove(path)
	}
	if len(args) < 3 || args[0] != "set" {
		return errors.New("account set USER PROFILE... or account delete USER")
	}
	for _, id := range args[2:] {
		if !slices.Contains(ids, id) {
			return errors.New("unknown profile")
		}
	}
	raw, err := io.ReadAll(io.LimitReader(input, 1025))
	pass := strings.TrimRight(string(raw), "\r\n")
	if err != nil || len(raw) > 1024 || len(pass) < 16 || strings.ContainsAny(pass, "\n\r") {
		return errors.New("supply one random password of 16 to 1023 bytes on stdin")
	}
	a := account{Salt: rand.Text(), Profiles: args[2:]}
	a.Hash, err = derive(a.Salt, pass)
	if err != nil {
		return err
	}
	return atomicJSON(path, a)
}

var hashSlots = make(chan struct{}, 2)

func (s *service) access(r *http.Request) ([]string, int) {
	if s.auth.allows(r) {
		return s.ids, 0
	}
	user, pass, ok := r.BasicAuth()
	if !ok || s.dir == "" || user == s.auth.username || !validID.MatchString(user) {
		return nil, 401
	}
	path := accountPath(s.dir, user)
	data, err := os.ReadFile(path)
	var a account
	if err != nil || decode(bytes.NewReader(data), &a) != nil || len(a.Salt) < 16 {
		return nil, 401
	}
	select {
	case hashSlots <- struct{}{}:
	default:
		return nil, 503
	}
	defer func() { <-hashSlots }()
	if !a.verify(pass) {
		return nil, 401
	}
	current, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(data, current) {
		return nil, 401
	}
	var ids []string
	for _, id := range s.ids {
		if slices.Contains(a.Profiles, id) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, 403
	}
	return ids, 0
}
