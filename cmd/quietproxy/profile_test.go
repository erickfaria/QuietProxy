package main

import (
	"os"
	"sync"
	"testing"
	"time"
)

func instant(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestWeek(t *testing.T) {
	s := schedule{true, "America/Sao_Paulo", []string{"09:00-12:00,14:00-18:00", "00:00-24:00", "", "", "", "", "22:00-02:00"}}
	w, err := s.compile()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		wall string
		on   bool
	}{
		{"06T01:59", true}, {"06T02:00", false}, {"06T09:00", true}, {"06T12:00", false}, {"06T14:01", true}, {"07T23:59", true}, {"08T00:00", false}, {"12T22:00", true},
	} {
		if w.allowed(instant("2025-01-"+tc.wall+":00-03:00")) != tc.on {
			t.Fatal(tc)
		}
	}
	if got := w.next(instant("2025-01-06T12:00:00-03:00")); got == nil || got.Hour() != 14 {
		t.Fatal(got)
	}
	for _, bad := range []string{"00:00-00:00", "24:00-02:00", "08:00-25:20", "9:00-10:00", "no"} {
		s.Days[0] = bad
		if _, err := s.compile(); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestDST(t *testing.T) {
	s := schedule{true, "America/New_York", []string{"", "", "", "", "", "", "01:30-02:30"}}
	w, err := s.compile()
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{"2025-03-09T01:45:00-05:00", "2025-03-09T03:00:00-04:00"},
		{"2025-11-02T01:45:00-04:00", "2025-11-02T01:00:00-05:00"},
	} {
		got := w.next(instant(pair[0]))
		if got == nil || !got.Equal(instant(pair[1])) {
			t.Fatal(got)
		}
	}
	now := instant("2025-03-09T00:01:00-05:00")
	if _, err := deadline("2025-03-09T02:30", now, w.zone); err == nil {
		t.Fatal("missing hour")
	}
	if end, err := deadline("tomorrow", now, w.zone); err != nil || !end.Equal(instant("2025-03-10T00:00:00-04:00")) {
		t.Fatal(end, err)
	}
}

func TestRecovery(t *testing.T) {
	now := instant("2025-01-06T10:00:00Z")
	dir := t.TempDir()
	load := func() *profile {
		p := openProfile(dir, "main", new(gate), func() time.Time { return now })
		if p.gate.enabled() {
			t.Fatal("early forwarding")
		}
		p.tick()
		return p
	}
	p := load()
	until := now.Add(time.Hour)
	if err := p.update(func(c *config) error {
		c.Name = "Test"
		c.Schedule.Zone = "UTC"
		c.Schedule.Enabled = true
		c.Schedule.Days = []string{"09:00-12:00", "", "", "", "", "", ""}
		c.Override = &override{false, &until}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	p = load()
	c, s := p.snapshot()
	if c.Name != "Test" || s.State != "paused" || s.Reason != "temporary" || s.Remaining != 3600 || !s.Next.Equal(until) {
		t.Fatal(s)
	}
	now = until
	p = load()
	if !p.gate.enabled() || p.cfg.Override != nil {
		t.Fatal("expiry offline")
	}
	now = now.Add(-time.Minute)
	p.tick()
	if !p.gate.enabled() {
		t.Fatal("expired hold returned")
	}
	p.update(func(c *config) error { c.Override = &override{false, nil}; return nil })
	if load().gate.enabled() {
		t.Fatal("manual pause")
	}
	p.update(func(c *config) error { c.Override = nil; c.Default = true; return nil })
	now = now.Add(3 * time.Hour)
	p.tick()
	if p.gate.enabled() {
		t.Fatal("schedule should beat default")
	}
	p.update(func(c *config) error { c.Schedule.Enabled = false; return nil })
	if !load().gate.enabled() {
		t.Fatal("default")
	}
	if err := os.WriteFile(p.path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	p = load()
	if p.fault == nil || p.gate.enabled() {
		t.Fatal("corrupt")
	}
}
func TestConcurrentTicks(t *testing.T) {
	p := openProfile("", "main", new(gate), time.Now)
	var wg sync.WaitGroup
	for i := range 40 {
		wg.Go(func() {
			p.update(func(c *config) error { c.Override = &override{i%2 == 0, nil}; return nil })
			p.tick()
			p.snapshot()
		})
	}
	wg.Wait()
	if p.gate.enabled() != p.cfg.Override.Allow {
		t.Fatal("stale decision")
	}
}

func TestStatusBetweenDeadlineAndTick(t *testing.T) {
	now := instant("2026-05-04T12:00:00Z")
	p := openProfile("", "main", new(gate), func() time.Time { return now })
	defer p.gate.set(false)
	end := now.Add(time.Second)
	if err := p.hold(true, &end); err != nil {
		t.Fatal(err)
	}
	now = end
	_, s := p.snapshot()
	if s.State != "active" || s.Reason != "temporary" || s.Next == nil || !s.Next.Equal(end) || !p.gate.enabled() {
		t.Fatal(s)
	}
	p.tick()
	_, s = p.snapshot()
	if s.State != "paused" || s.Reason != "default" || s.Next != nil {
		t.Fatal(s)
	}
}

func TestFaultIsLocal(t *testing.T) {
	dir := t.TempDir()
	a := openProfile(dir, "main", new(gate), time.Now)
	b := openProfile(dir, "work", new(gate), time.Now)
	defer a.gate.set(false)
	defer b.gate.set(false)
	if a.hold(true, nil) != nil || b.hold(true, nil) != nil {
		t.Fatal("initial write")
	}
	a.path = dir // Renaming a file over a directory must fail.
	if a.hold(false, nil) != unavailable || a.gate.enabled() || !b.gate.enabled() {
		t.Fatal("storage failure isolation")
	}
	if a.hold(true, nil) != unavailable {
		t.Fatal("fault bypass")
	}
	_, state := a.snapshot()
	if state.Reason != "error" || state.State != "paused" {
		t.Fatal(state)
	}
}

func TestServerClockAndDates(t *testing.T) {
	now := instant("2026-01-05T02:30:00Z")
	p := openProfile("", "main", new(gate), func() time.Time { return now })
	if p.week.zone != time.Local || p.cfg.Schedule.Zone != "Local" {
		t.Fatal("expected server clock")
	}
	if p.cfg.format(now) != "05-01-2026 02:30" {
		t.Fatal("default format")
	}
	c := p.cfg
	c.Schedule.Zone = "UTC"
	if c.zone() != "Local" {
		t.Fatal("old empty default")
	}
	c.Schedule.Days[0] = "10:00-12:00"
	if c.zone() != "UTC" {
		t.Fatal("shifted user's existing schedule")
	}
	c.DateFormat = "MM/DD/YYYY"
	if c.format(now) != "01/05/2026 02:30" {
		t.Fatal("alternate format")
	}
}
