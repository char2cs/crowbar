package alarm_test

import (
	"context"
	"log/slog"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/alarm"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	store "github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/alarm"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"
)

const demoID = extension.ID("demo")

const far = uint64(1_000_000_000)

type pretend struct {
	mu     sync.Mutex
	now    time.Time
	offset time.Duration
	armed  chan time.Time
	fired  chan struct{}
	zones  chan struct{}
}

func (p *pretend) Now() time.Time {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.now
}

func (p *pretend) set(
	ms int64,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.now = time.UnixMilli(ms)
}

func (p *pretend) Arm(
	at time.Time,
) error {
	p.armed <- at
	return nil
}

func (p *pretend) Fired() <-chan struct{} {
	return p.fired
}

func (p *pretend) Close() error {
	return nil
}

func (p *pretend) Resolve(
	wall string,
) (
	time.Time,
	error,
) {
	hours, err := strconv.Atoi(wall)
	p.mu.Lock()
	defer p.mu.Unlock()
	return time.UnixMilli(0).Add(time.Duration(hours)*time.Hour + p.offset), err
}

func (p *pretend) Wall(
	moment time.Time,
) string {
	return strconv.FormatInt(moment.UnixMilli(), 10)
}

func (p *pretend) Changed() <-chan struct{} {
	return p.zones
}

func (p *pretend) moveZone(
	offset time.Duration,
) {
	p.mu.Lock()
	p.offset = offset
	p.mu.Unlock()
	p.zones <- struct{}{}
}

type counted struct {
	n  int
	mu sync.Mutex
}

func (c *counted) New() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
	return "r" + strconv.Itoa(c.n)
}

type sent chan courier.Errand

func (s sent) Send(
	errands ...courier.Errand,
) {
	for _, errand := range errands {
		s <- errand
	}
}

type world struct {
	clock   *pretend
	sent    sent
	records *memory.Backend[store.Record, string]
	ids     *counted
}

func newWorld(
	t *testing.T,
) (
	given *world,
) {
	t.Helper()
	return &world{
		clock: &pretend{
			now:   time.UnixMilli(0),
			armed: make(chan time.Time, 64),
			fired: make(chan struct{}),
			zones: make(chan struct{}),
		},
		sent:    make(sent, 64),
		records: memory.NewBackend(func(held store.Record) string { return held.ID }),
		ids:     &counted{},
	}
}

func (w *world) build() (
	alarm.Setter,
	alarm.Kept,
	alarm.Upkeep,
) {
	writer, reader := store.New(w.records)
	return alarm.New(alarm.Ports{
		Writer:      writer,
		Reader:      reader,
		Timer:       w.clock,
		Zone:        w.clock,
		Now:         w.clock.Now,
		Identifiers: w.ids,
		Sender:      w.sent,
		Logger:      slog.New(slog.DiscardHandler),
	})
}

func (w *world) running(
	t *testing.T,
) (
	setter alarm.Setter,
) {
	t.Helper()
	setter, _, upkeep := w.build()
	require.NoError(t, setter.Set(t.Context(), demoID, "far", "s9", alarm.Moment{AtMs: far}))
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		upkeep.Run(ctx)
	}()
	t.Cleanup(func() {
		stop()
		<-done
	})
	return setter
}

func (w *world) armedFor(
	ms int64,
) {
	for at := range w.clock.armed {
		if at.UnixMilli() == ms {
			return
		}
	}
}

func payloads(
	errands []courier.Errand,
) (
	held []string,
) {
	for _, errand := range errands {
		held = append(held, errand.Payload)
	}
	return held
}

func undelivered(
	t *testing.T,
	kept alarm.Kept,
) (
	held []string,
) {
	t.Helper()
	errands, err := kept.Undelivered(t.Context(), demoID)
	require.NoError(t, err)
	return payloads(errands)
}

func set(
	t *testing.T,
	setter alarm.Setter,
	key string,
	at uint64,
) {
	t.Helper()
	require.NoError(t, setter.Set(t.Context(), demoID, key, "s1", alarm.Moment{AtMs: at}))
}

func TestClockwork_ADueAlarmIsSentOnceItsTimeHasCome(t *testing.T) {
	given := newWorld(t)
	setter := given.running(t)
	set(t, setter, "a", 50)
	given.armedFor(50)

	given.clock.fired <- struct{}{}
	given.armedFor(50)
	require.Empty(t, given.sent, "a fired timer only means look again")

	given.clock.set(50)
	given.clock.fired <- struct{}{}

	errand := <-given.sent
	assert.Equal(t, "alarm.due", errand.Event)
	assert.Equal(t, "s1", errand.SpaceID)
	assert.JSONEq(t, `{"due-ms":50,"key":"a"}`, errand.Payload)
}

func TestClockwork_TwoDueAtOneMomentBothCome(t *testing.T) {
	given := newWorld(t)
	setter, _, _ := given.build()
	set(t, setter, "a", 50)
	set(t, setter, "b", 50)
	given.clock.set(50)

	_, _, upkeep := given.build()
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	go upkeep.Run(ctx)

	got := []string{(<-given.sent).Payload, (<-given.sent).Payload}
	assert.ElementsMatch(t, []string{`{"due-ms":50,"key":"a"}`, `{"due-ms":50,"key":"b"}`}, got)
}

type keptCase struct {
	name string
	act  func(t *testing.T, setter alarm.Setter, kept alarm.Kept, upkeep alarm.Upkeep)
	want []string
}

func (tt keptCase) check(t *testing.T) {
	given := newWorld(t)
	setter, kept, upkeep := given.build()
	given.clock.set(100)

	tt.act(t, setter, kept, upkeep)

	assert.Equal(t, tt.want, undelivered(t, kept))
	_, reopened, _ := given.build()
	assert.Equal(t, tt.want, undelivered(t, reopened))
}

func replaced(
	t *testing.T,
	setter alarm.Setter,
	_ alarm.Kept,
	_ alarm.Upkeep,
) {
	t.Helper()
	set(t, setter, "a", 10)
	set(t, setter, "a", 20)
}

func cleared(
	t *testing.T,
	setter alarm.Setter,
	_ alarm.Kept,
	_ alarm.Upkeep,
) {
	t.Helper()
	set(t, setter, "a", 10)
	require.NoError(t, setter.Clear(t.Context(), demoID, "a"))
}

func handled(
	t *testing.T,
	setter alarm.Setter,
	kept alarm.Kept,
	_ alarm.Upkeep,
) {
	t.Helper()
	set(t, setter, "a", 10)
	errands, err := kept.Undelivered(t.Context(), demoID)
	require.NoError(t, err)
	require.NoError(t, kept.Delivered(t.Context(), errands[0]))
}

func setAgainWhileHandled(
	t *testing.T,
	setter alarm.Setter,
	kept alarm.Kept,
	_ alarm.Upkeep,
) {
	t.Helper()
	set(t, setter, "a", 10)
	errands, err := kept.Undelivered(t.Context(), demoID)
	require.NoError(t, err)
	set(t, setter, "a", 30)
	require.NoError(t, kept.Delivered(t.Context(), errands[0]))
}

func ownerRemoved(
	t *testing.T,
	setter alarm.Setter,
	_ alarm.Kept,
	upkeep alarm.Upkeep,
) {
	t.Helper()
	set(t, setter, "a", 10)
	require.NoError(t, upkeep.ForgetOwner(t.Context(), demoID))
}

func spaceDeleted(
	t *testing.T,
	setter alarm.Setter,
	_ alarm.Kept,
	upkeep alarm.Upkeep,
) {
	t.Helper()
	set(t, setter, "a", 10)
	require.NoError(t, setter.Set(t.Context(), demoID, "b", "s2", alarm.Moment{AtMs: 10}))
	require.NoError(t, upkeep.ForgetSpace(t.Context(), "s1"))
}

func notYetDue(
	t *testing.T,
	setter alarm.Setter,
	_ alarm.Kept,
	_ alarm.Upkeep,
) {
	t.Helper()
	set(t, setter, "a", 101)
}

func TestClockwork_WhatIsStillOwed(t *testing.T) {
	tests := []keptCase{
		{name: "setting a key again replaces it", act: replaced, want: []string{`{"due-ms":20,"key":"a"}`}},
		{name: "a cleared one never comes", act: cleared},
		{name: "a handled one is gone", act: handled},
		{name: "one set again while it was handled stays", act: setAgainWhileHandled, want: []string{`{"due-ms":30,"key":"a"}`}},
		{name: "removing the extension takes its alarms", act: ownerRemoved},
		{name: "deleting a space takes only its alarms", act: spaceDeleted, want: []string{`{"due-ms":10,"key":"b"}`}},
		{name: "one not yet due is not owed", act: notYetDue},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestClockwork_HoldsTheSpacesOfItsAlarms(t *testing.T) {
	given := newWorld(t)
	setter, kept, _ := given.build()
	set(t, setter, "a", 10)
	set(t, setter, "b", far)

	spaces, err := kept.Spaces(t.Context(), demoID)

	require.NoError(t, err)
	assert.Equal(t, []string{"s1"}, spaces)
}

func TestClockwork_ALocalTimeFollowsTheZone(t *testing.T) {
	given := newWorld(t)
	setter := given.running(t)
	require.NoError(t, setter.Set(t.Context(), demoID, "a", "s1", alarm.Moment{Local: "2"}))
	given.armedFor(int64(2 * time.Hour / time.Millisecond))

	given.clock.moveZone(-time.Hour)

	given.armedFor(int64(time.Hour / time.Millisecond))
}

func TestClockwork_AnUnreadableLocalTimeIsRefused(t *testing.T) {
	setter, _, _ := newWorld(t).build()

	err := setter.Set(t.Context(), demoID, "a", "s1", alarm.Moment{Local: "soon"})

	require.Error(t, err)
}

func TestClockwork_TellsTheTimeOnTheWall(t *testing.T) {
	given := newWorld(t)
	given.clock.set(5)
	setter, _, _ := given.build()

	assert.Equal(t, "5", setter.LocalNow())
}
