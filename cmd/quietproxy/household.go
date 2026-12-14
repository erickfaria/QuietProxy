package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func (s *service) get(id string) *profile {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.profiles[id]
}
func (s *service) profileIDs() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.ids // append-only, existing elements never change
}

func homeID(n int) string               { return "home" + strconv.Itoa(n) }
func homeSpec(n int) string             { return fmt.Sprintf("%s:%d:%d", homeID(n), 5221+n, 7776+n) }
func profileFile(dir, id string) string { return filepath.Join(dir, "profile-"+id+".json") }

// Only re-open profiles explicitly created in the panel. Retired
// EXTRA_PROFILES records must never turn into new listeners.
func (s *service) startupPairs() ([]pair, error) {
	extra := s.extra
	for n := 2; n <= 32; n++ {
		id := homeID(n)
		b, err := os.ReadFile(profileFile(s.dir, id))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var c config
		if unpack(b, &c) != nil || c.ID != id {
			log.Printf("Cannot restore %s from disk. Check the data volume before using this profile.", id)
			continue
		}
		if !c.Home {
			continue
		}
		extra = appendSpec(extra, homeSpec(n))
	}
	pairs, err := bindings(s.admin, s.chat, s.media, extra)
	if err == nil {
		s.extra = extra
	}
	return pairs, err
}
func appendSpec(extra, spec string) string {
	if extra == "" {
		return spec
	}
	return extra + "," + spec
}

var noPair = errors.New("no_available_pair")

func (s *service) create(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 80 || strings.ContainsAny(name, "\r\n") {
		return "", errors.New("invalid_name")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || s.dir == "" || s.failures == nil {
		return "", unavailable
	}
	for _, p := range s.profiles {
		p.mu.Lock()
		duplicate := strings.EqualFold(p.cfg.Name, name)
		p.mu.Unlock()
		if duplicate {
			return "", errors.New("duplicate_name")
		}
	}
	for n := 2; n <= 32; n++ {
		id := homeID(n)
		if s.profiles[id] != nil {
			continue
		}
		path := profileFile(s.dir, id)
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			if err != nil {
				return "", unavailable
			}
			continue
		}
		extra := appendSpec(s.extra, homeSpec(n))
		pairs, err := bindings(s.admin, s.chat, s.media, extra)
		if err != nil {
			continue
		}
		b := pairs[len(pairs)-1]
		if primary := s.profiles["main"]; primary != nil {
			collision := false
			for _, v := range []string{primary.chat, primary.media, os.Getenv("ADMIN_PORT")} {
				if v == port(b.chat) || v == port(b.media) {
					collision = true
				}
			}
			if collision {
				continue
			}
		}
		p := openProfile("", id, new(gate), time.Now)
		ls, err := listenPair(b, p)
		if err != nil {
			continue
		}
		p.path = path
		c := p.cfg
		c.Name = name
		c.Home = true
		if err := p.install(c, true); err != nil {
			for _, l := range ls {
				l.Close()
			}
			return "", err
		}
		s.extra = extra
		s.profiles[id] = p
		s.ids = append(s.ids, id)
		s.dynamic = append(s.dynamic, ls...)
		s.start(ls)
		return id, nil
	}
	return "", noPair
}

func (s *service) start(ls []bound) {
	for _, b := range ls {
		go func() { s.failures <- b.gate.serve(b.Listener, b.route) }()
	}
}
func port(addr string) string { _, p, _ := net.SplitHostPort(addr); return p }

func listenPair(b pair, p *profile) ([]bound, error) {
	var all []bound
	for _, r := range []route{
		{b.chat, "g.whatsapp.net:5222", true},
		{b.media, "whatsapp.net:443", false},
	} {
		l, err := net.Listen("tcp", r.address)
		if err != nil {
			for _, prev := range all {
				prev.Close()
			}
			return nil, err
		}
		all = append(all, bound{l, r, p.gate})
	}
	p.chat = port(all[0].Addr().String())
	p.media = port(all[1].Addr().String())
	if b.id == "main" {
		if v := os.Getenv("CHAT_PORT"); v != "" {
			p.chat = v
		}
		if v := os.Getenv("MEDIA_PORT"); v != "" {
			p.media = v
		}
	}
	return all, nil
}
