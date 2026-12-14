package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type config struct {
	Home       bool      `json:"home,omitempty"`
	DateFormat string    `json:"date_format,omitempty"`
	Version    int       `json:"version"`
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Default    bool      `json:"default_allowed"`
	Schedule   schedule  `json:"schedule"`
	Override   *override `json:"override"`
}
type profile struct {
	chat, media string
	mu          sync.Mutex
	id, path    string
	gate        *gate
	cfg         config
	week        *week
	fault       error
	now         func() time.Time
	applied     time.Time
}

func decode(r io.Reader, v any) error {
	d := json.NewDecoder(r)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("unexpected_data")
	}
	return nil
}

func save(path string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return atomicJSON(path, record{data, fmt.Sprintf("%x", sha256.Sum256(data))})
}

func atomicJSON(path string, v any) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".pending-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(v)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return err
	}
	folder, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer folder.Close()
	return folder.Sync()
}

var unavailable = errors.New("profile_storage_error")

func openProfile(dir, id string, g *gate, now func() time.Time) *profile {
	initial := config{Version: 1, ID: id, Name: id, Schedule: schedule{Zone: "Local", Days: make([]string, 7)}}
	p := &profile{id: id, gate: g, now: now, cfg: initial}
	p.week, _ = initial.Schedule.compile()
	if dir != "" {
		p.path = filepath.Join(dir, "profile-"+id+".json")
		data, err := os.ReadFile(p.path)
		if err == nil {
			var saved config
			if unpack(data, &saved) != nil || p.install(saved, false) != nil {
				p.fail()
			}
		} else if !os.IsNotExist(err) || p.install(initial, true) != nil {
			p.fail()
		}
	}
	return p
}

func (p *profile) fail() {
	if p.fault == nil {
		log.Printf("Profile %s paused: check data file and permissions", p.id)
	}
	p.fault = unavailable
	p.gate.set(false)
}

// Install only validated, durable changes. The caller serializes mutations.
func (p *profile) install(c config, persist bool) error {
	if c.Version != 1 || c.ID != p.id || strings.TrimSpace(c.Name) == "" || len(c.Name) > 80 {
		return errors.New("invalid_profile")
	}
	if o := c.Override; o != nil && o.Until != nil && (o.Until.IsZero() || o.Until.Year() > 9998) {
		return errors.New("invalid_time")
	}
	if c.DateFormat != "" && layouts[c.DateFormat] == "" {
		return errors.New("invalid_date_format")
	}
	c.Schedule.Zone = c.zone()
	w, err := c.Schedule.compile()
	if err != nil {
		return err
	}
	if persist && p.path != "" {
		if err := save(p.path, c); err != nil {
			p.fail()
			return unavailable
		}
	}
	p.cfg, p.week = c, w
	return nil
}

func (p *profile) update(change func(*config) error) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.fault != nil {
		return p.fault
	}
	c := p.cfg
	if err := change(&c); err != nil {
		return err
	}
	if err := p.install(c, true); err != nil {
		return err
	}
	p.apply(p.now())
	return p.fault
}

func (p *profile) apply(now time.Time) {
	if p.fault != nil {
		return
	}
	if o := p.cfg.Override; o != nil && o.Until != nil && !now.Before(*o.Until) {
		c := p.cfg
		c.Override = nil
		if err := p.install(c, true); err != nil {
			return
		}
	}
	on, _ := p.cfg.decision(p.week, now)
	p.gate.set(on)
	p.applied = now
}
func (p *profile) tick() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.apply(p.now())
}

type status struct {
	Chat        string     `json:"chat_port"`
	Media       string     `json:"media_port"`
	Connections int64      `json:"connections"`
	Scheduled   bool       `json:"scheduled"`
	Clock       time.Time  `json:"clock"`
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	State       string     `json:"state"`
	Reason      string     `json:"reason"`
	Until       *time.Time `json:"until"`
	Remaining   int        `json:"remaining_seconds"`
	Next        *time.Time `json:"next_change"`
	Zone        string     `json:"timezone"`
}

func (p *profile) snapshot() (config, status) {
	p.mu.Lock()
	defer p.mu.Unlock()
	c, w, now := p.cfg, p.week, p.now()
	s := status{Chat: p.chat, Media: p.media, Connections: p.gate.connected.Load(), Scheduled: c.Schedule.Enabled, Clock: now.In(w.zone), ID: p.id, Name: c.Name, State: "paused", Zone: c.Schedule.Zone}
	if p.fault != nil {
		s.Reason = "error"
		return c, s
	}
	if p.gate.enabled() {
		s.State = "active"
	}
	// A read can arrive between a wall-clock boundary and the next tick.
	// Describe the policy actually applied to the sockets. Keep the boundary
	// visible so the panel can refresh without mutating state on GET.
	if want, _ := c.decision(w, now); want != (s.State == "active") && !p.applied.IsZero() {
		now = p.applied
	}
	_, s.Reason = c.decision(w, now)
	if s.Reason == "temporary" {
		end := c.Override.Until.In(w.zone)
		s.Until = &end
		s.Remaining = int(end.Unix() - now.Unix())
		if end.Nanosecond() > now.Nanosecond() {
			s.Remaining++
		}
	}
	s.Next = c.nextChange(w, now)
	return c, s
}
