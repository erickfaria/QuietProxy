package main

import (
	"errors"
	"strings"
	"time"
	_ "time/tzdata"
)

// Days starts on Monday. Each entry holds comma-separated allowed ranges.
type schedule struct {
	Enabled bool     `json:"enabled"`
	Zone    string   `json:"timezone"`
	Days    []string `json:"days"`
}
type override struct {
	Allow bool       `json:"allow"`
	Until *time.Time `json:"until"`
}

type week struct {
	zone    *time.Location
	minutes [7 * 1440]bool
	mixed   bool
}

var badSchedule = errors.New("invalid_schedule")

func minute(s string) (int, error) {
	if s == "24:00" {
		return 1440, nil
	}
	t, err := time.Parse("15:04", s)
	if err != nil || len(s) != 5 {
		return 0, badSchedule
	}
	return t.Hour()*60 + t.Minute(), nil
}

func (s schedule) compile() (*week, error) {
	if len(s.Days) != 7 || s.Zone == "" || s.Zone == "Local" || len(s.Zone) > 100 {
		return nil, badSchedule
	}
	zone, err := time.LoadLocation(s.Zone)
	if err != nil {
		return nil, badSchedule
	}
	w := &week{zone: zone}
	for day, line := range s.Days {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if len(line) > 256 {
			return nil, badSchedule
		}
		for _, span := range strings.Split(line, ",") {
			a, b, ok := strings.Cut(strings.TrimSpace(span), "-")
			start, e1 := minute(strings.TrimSpace(a))
			end, e2 := minute(strings.TrimSpace(b))
			if !ok || e1 != nil || e2 != nil || start == 1440 || start == end {
				return nil, badSchedule
			}
			if end < start {
				end += 1440
			}
			for i := start; i < end; i++ {
				w.minutes[(day*1440+i)%len(w.minutes)] = true
			}
		}
	}
	for _, on := range w.minutes {
		if on != w.minutes[0] {
			w.mixed = true
			break
		}
	}
	return w, nil
}

func (w *week) allowed(t time.Time) bool {
	t = t.In(w.zone)
	return w.minutes[((int(t.Weekday())+6)%7)*1440+t.Hour()*60+t.Minute()]
}

// Walk real minutes, including both occurrences of a repeated wall time.
// A skipped transition can remove an entire window for one week.
func (w *week) next(now time.Time) *time.Time {
	if !w.mixed {
		return nil
	}
	start := w.allowed(now)
	t := now.Truncate(time.Minute)
	for range 15 * 1440 {
		t = t.Add(time.Minute)
		if w.allowed(t) != start {
			local := t.In(w.zone)
			return &local
		}
	}
	return nil
}

func (c config) decision(w *week, now time.Time) (bool, string) {
	if o := c.Override; o != nil {
		if o.Until == nil {
			return o.Allow, "manual"
		}
		if now.Before(*o.Until) {
			return o.Allow, "temporary"
		}
	}
	if c.Schedule.Enabled {
		return w.allowed(now), "schedule"
	}
	return c.Default, "default"
}

func (c config) nextChange(w *week, now time.Time) *time.Time {
	state, why := c.decision(w, now)
	if why == "manual" {
		return nil
	}
	if why == "temporary" {
		now = c.Override.Until.In(w.zone)
		if after, _ := c.decision(w, now); after != state {
			return &now
		}
	}
	if c.Schedule.Enabled {
		return w.next(now)
	}
	return nil
}

// Resolve an exact local minute, rejecting nonexistent times in spring.
// For repeated times use the first future occurrence.
func deadline(value string, now time.Time, zone *time.Location) (time.Time, error) {
	local := now.In(zone)
	tomorrow := value == "tomorrow"
	var target time.Time
	if !tomorrow {
		var err error
		target, err = time.Parse("2006-01-02T15:04", value)
		if err != nil {
			return time.Time{}, errors.New("invalid_time")
		}
	}
	t := now.Truncate(time.Minute)
	if !tomorrow {
		y, m, d := target.Date()
		t = time.Date(y, m, d, target.Hour(), target.Minute(), 0, 0, zone).Add(-3 * time.Hour)
	}
	for range 27 * 60 {
		t = t.Add(time.Minute)
		if !t.After(now) {
			continue
		}
		wall := t.In(zone)
		if (tomorrow && wall.YearDay() != local.YearDay()) || (!tomorrow && wall.Format("2006-01-02T15:04") == value) {
			return wall, nil
		}
	}
	return time.Time{}, errors.New("invalid_time")
}
