package clock_test

import (
	"testing"
	"time"

	fakeclock "github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/host/clock"
)

type sleepCase struct {
	name   string
	pauses []time.Duration
}

func (tc sleepCase) run(t *testing.T) {
	source := fakeclock.NewClock(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
	port := clock.New(tableOver(source))
	before := port.Now()
	var total time.Duration
	for _, pause := range tc.pauses {
		port.Sleep(pause)
		total += pause
	}
	if got := source.Slept(); len(got) != len(tc.pauses) {
		t.Fatalf("slept %v, want %v", got, tc.pauses)
	}
	if port.Now().Sub(before) != total {
		t.Fatalf("now advanced %v, want %v", port.Now().Sub(before), total)
	}
}

func TestSleepGoesToTheRuntime(t *testing.T) {
	cases := []sleepCase{
		{"one pause", []time.Duration{150 * time.Millisecond}},
		{"retry backoffs", []time.Duration{150 * time.Millisecond, 150 * time.Millisecond}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
