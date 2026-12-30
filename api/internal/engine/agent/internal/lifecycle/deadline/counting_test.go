package deadline_test

import (
	"context"
	"errors"
	"testing"
	"time"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/deadline"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
)

type records struct {
	held    record.Record
	failing error
}

func (r *records) Get(
	context.Context,
	string,
) (
	record.Record,
	error,
) {
	return r.held, r.failing
}

func (r *records) Apply(
	_ context.Context,
	c asynxModels.Command[record.Record],
) (
	record.Record,
	error,
) {
	if r.failing != nil {
		return record.Record{}, r.failing
	}
	if err := c.Validate(&r.held); err != nil {
		return record.Record{}, err
	}
	r.held = c.EmitEvent(&r.held)
	return r.held, nil
}

type alarm struct {
	at   time.Time
	ring func()
}

type clock struct {
	now    time.Time
	alarms map[int]alarm
	next   int
}

func newClock() (c *clock) {
	return &clock{now: time.Unix(1000, 0), alarms: map[int]alarm{}}
}

func (c *clock) Now() time.Time { return c.now }

func (c *clock) After(
	wait time.Duration,
	ring func(),
) (stop func()) {
	c.next++
	armed := c.next
	c.alarms[armed] = alarm{at: c.now.Add(wait), ring: ring}
	return func() { delete(c.alarms, armed) }
}

func (c *clock) pass(
	wait time.Duration,
) {
	c.now = c.now.Add(wait)
	for id, due := range c.alarms {
		c.ring(id, due)
	}
}

func (c *clock) ring(
	id int,
	due alarm,
) {
	if due.at.After(c.now) {
		return
	}
	delete(c.alarms, id)
	due.ring()
}

type world struct {
	records   *records
	clock     *clock
	expired   []string
	deadlines deadline.Limit
}

func newWorld() (w *world) {
	w = &world{records: &records{held: record.Record{ID: "t1"}}, clock: newClock()}
	w.restart()
	return w
}

func (w *world) restart() {
	w.clock.alarms = map[int]alarm{}
	w.deadlines = deadline.New(deadline.Deps{
		Records: w.records, Now: w.clock.Now, After: w.clock.After, Expire: w.expire,
	})
}

func (w *world) expire(
	_ context.Context,
	threadID string,
) {
	w.expired = append(w.expired, threadID)
}

type action func(t *testing.T, w *world)

func arm(
	limit time.Duration,
) action {
	return func(
		t *testing.T,
		w *world,
	) {
		t.Helper()
		require.NoError(t, w.deadlines.Arm(t.Context(), "t1", limit))
	}
}

func is(
	state background.State,
) action {
	return func(
		t *testing.T,
		w *world,
	) {
		t.Helper()
		w.deadlines.Hold(t.Context(), "t1", quiet.Verdict{State: state})
	}
}

func pass(
	wait time.Duration,
) action {
	return func(
		_ *testing.T,
		w *world,
	) {
		w.clock.pass(wait)
	}
}

func restart(
	_ *testing.T,
	w *world,
) {
	w.restart()
}

func TestDeadlines_CountOnlyTheTimeTheAgentWorks(t *testing.T) {
	const limit = 10 * time.Minute
	var (
		working = is(background.StateWorking)
		waiting = is(background.StateWaiting)
		still   = is(background.StateQuiet)
	)
	tests := []struct {
		name    string
		do      []action
		expired int
	}{
		{name: "the time runs out while it works", do: []action{arm(limit), working, pass(limit)}, expired: 1},
		{name: "not before", do: []action{arm(limit), working, pass(limit - time.Second)}},
		{name: "waiting for a person does not count", do: []action{arm(limit), working, pass(time.Minute), waiting, pass(time.Hour), working, pass(8 * time.Minute)}},
		{name: "the stretches add up", do: []action{arm(limit), working, pass(6 * time.Minute), waiting, pass(time.Hour), working, pass(4 * time.Minute)}, expired: 1},
		{name: "quiet ends it, so what a person asks next is not cut off", do: []action{arm(limit), working, pass(6 * time.Minute), still, working, pass(24 * time.Hour)}},
		{name: "an old limit of a chat cut off by a restart is gone once it is quiet", do: []action{arm(limit), working, pass(6 * time.Minute), restart, still, working, pass(24 * time.Hour)}},
		{name: "a new message starts over", do: []action{arm(limit), working, pass(6 * time.Minute), arm(limit), pass(6 * time.Minute)}},
		{name: "and then runs out", do: []action{arm(limit), working, pass(6 * time.Minute), arm(limit), pass(limit)}, expired: 1},
		{name: "a message to a chat that waits counts once it works", do: []action{waiting, arm(limit), pass(time.Hour), working, pass(limit)}, expired: 1},
		{name: "no limit", do: []action{working, pass(24 * time.Hour)}},
		{name: "a message without one lifts it", do: []action{arm(limit), working, arm(0), pass(24 * time.Hour)}},
		{name: "it runs out once", do: []action{arm(limit), working, pass(limit), still, working, pass(limit)}, expired: 1},
		{name: "what was worked survives a restart", do: []action{arm(limit), working, pass(6 * time.Minute), waiting, restart, working, pass(4 * time.Minute)}, expired: 1},
		{name: "a restart does not shorten it", do: []action{arm(limit), working, pass(6 * time.Minute), waiting, restart, working, pass(3 * time.Minute)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Len(t, played(t, tc.do).expired, tc.expired)
		})
	}
}

func played(
	t *testing.T,
	actions []action,
) (w *world) {
	t.Helper()
	w = newWorld()
	for _, act := range actions {
		act(t, w)
	}
	return w
}

func TestDeadlinesArm_ReportsALimitItCouldNotKeep(t *testing.T) {
	w := newWorld()
	w.records.failing = errors.New("boom")

	err := w.deadlines.Arm(t.Context(), "t1", time.Minute)

	require.ErrorIs(t, err, w.records.failing)
}
