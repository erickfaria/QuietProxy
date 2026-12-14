package main

import (
	"errors"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

type service struct {
	mu                        sync.RWMutex
	admin, chat, media, extra string
	failures                  chan error
	stopped                   bool
	dynamic                   []bound
	auth                      adminAuth
	dir                       string
	ids                       []string
	profiles                  map[string]*profile
}

type pair struct{ id, chat, media string }

func bindings(admin, chat, media, extra string) ([]pair, error) {
	used := map[int]bool{}
	reserve := func(addr string) error {
		_, port, err := net.SplitHostPort(addr)
		if err != nil {
			return err
		}
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 || used[n] {
			return errors.New("invalid or conflicting port: " + port)
		}
		used[n] = true
		return nil
	}
	for _, addr := range []string{admin, chat, media} {
		if err := reserve(addr); err != nil {
			return nil, err
		}
	}
	pairs := []pair{{"main", chat, media}}
	if extra == "" {
		return pairs, nil
	}
	hostC, _, _ := net.SplitHostPort(chat)
	hostM, _, _ := net.SplitHostPort(media)
	ids := map[string]bool{"main": true}
	for _, spec := range strings.Split(extra, ",") {
		parts := strings.Split(strings.TrimSpace(spec), ":")
		if len(parts) != 3 || !validID.MatchString(parts[0]) || ids[parts[0]] || len(pairs) >= 32 {
			return nil, errors.New("invalid EXTRA_PROFILES: use unique id:chat:media entries, up to 31 extras")
		}
		ids[parts[0]] = true
		p := pair{parts[0], net.JoinHostPort(hostC, parts[1]), net.JoinHostPort(hostM, parts[2])}
		if err := reserve(p.chat); err != nil {
			return nil, err
		}
		if err := reserve(p.media); err != nil {
			return nil, err
		}
		pairs = append(pairs, p)
	}
	return pairs, nil
}

func (s *service) tick() {
	for _, id := range s.profileIDs() {
		s.get(id).tick()
	}
}
func (s *service) stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = true
	for _, b := range s.dynamic {
		b.Close()
	}
	for _, p := range s.profiles {
		p.gate.set(false)
	}
}

type bound struct {
	net.Listener
	route route
	gate  *gate
}

func (s *service) bind(pairs []pair) ([]bound, error) {
	var all []bound
	for _, pair := range pairs {
		p := openProfile(s.dir, pair.id, new(gate), time.Now)
		s.profiles[pair.id] = p
		ls, err := listenPair(pair, p)
		if err != nil {
			for _, b := range all {
				b.Close()
			}
			return nil, err
		}
		all = append(all, ls...)
	}
	return all, nil
}
