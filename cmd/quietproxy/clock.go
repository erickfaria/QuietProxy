package main

import (
	"fmt"
	"time"
)

var layouts = map[string]string{
	"DD-MM-YYYY": "02-01-2006",
	"DD/MM/YYYY": "02/01/2006",
	"YYYY-MM-DD": "2006-01-02",
	"MM/DD/YYYY": "01/02/2006",
}

func (c config) format(t time.Time) string {
	layout := layouts[c.DateFormat]
	if layout == "" {
		layout = layouts["DD-MM-YYYY"]
	}
	return t.Format(layout + " 15:04")
}

func (c config) zone() string {
	// Older versions initialized every empty schedule to UTC. Never shift a
	// populated schedule, even if it is currently disabled.
	if c.DateFormat == "" && !c.Schedule.Enabled && c.Schedule.Zone == "UTC" {
		for _, d := range c.Schedule.Days {
			if d != "" {
				return "UTC"
			}
		}
		return "Local"
	}
	return c.Schedule.Zone
}

func zoneLabel(t time.Time) string {
	name := t.Format("MST")
	if name == "" || name[0] == '+' || name[0] == '-' || name == "UTC" {
		return "UTC" + t.Format("-07:00")
	}
	return fmt.Sprintf("%s (UTC%s)", name, t.Format("-07:00"))
}
