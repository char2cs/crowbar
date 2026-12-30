package announce_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/announce"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
)

const demoID = extension.ID("demo")

var errBroken = errors.New("broken")

type counted struct {
	n int
}

func (c *counted) New() string {
	c.n++
	return "r" + strconv.Itoa(c.n)
}

type holding struct {
	spaces []string
	err    error
}

func (h *holding) Spaces(
	context.Context,
	extension.ID,
) (
	[]string,
	error,
) {
	return h.spaces, h.err
}

func undelivered(
	t *testing.T,
	announcer announce.Started,
) (
	errands []courier.Errand,
) {
	t.Helper()
	errands, err := announcer.Undelivered(t.Context(), demoID)
	require.NoError(t, err)
	return errands
}

func receipts(
	errands []courier.Errand,
) (
	held []string,
) {
	for _, errand := range errands {
		held = append(held, errand.SpaceID+" "+errand.Receipt)
	}
	return held
}

type startedCase struct {
	name string
	act  func(t *testing.T, announcer announce.Started, rows, alarms *holding)
	want []string
}

func (tt startedCase) check(t *testing.T) {
	rows, alarms := &holding{spaces: []string{"s1"}}, &holding{}
	announcer := announce.New(&counted{}, rows, alarms)

	tt.act(t, announcer, rows, alarms)

	assert.Equal(t, tt.want, receipts(undelivered(t, announcer)))
}

func announced(
	t *testing.T,
	announcer announce.Started,
) {
	t.Helper()
	require.NoError(t, announcer.Announce(t.Context(), demoID))
}

func once(
	t *testing.T,
	announcer announce.Started,
	_ *holding,
	_ *holding,
) {
	t.Helper()
	announced(t, announcer)
}

func twiceWhileWaiting(
	t *testing.T,
	announcer announce.Started,
	_ *holding,
	_ *holding,
) {
	t.Helper()
	announced(t, announcer)
	announced(t, announcer)
}

func heldTwice(
	t *testing.T,
	announcer announce.Started,
	_ *holding,
	alarms *holding,
) {
	t.Helper()
	alarms.spaces = []string{"s2", "s1"}
	announced(t, announcer)
}

func deliveredThenAnnounced(
	t *testing.T,
	announcer announce.Started,
	_ *holding,
	_ *holding,
) {
	t.Helper()
	announced(t, announcer)
	require.NoError(t, announcer.Delivered(t.Context(), undelivered(t, announcer)[0]))
	announced(t, announcer)
}

func delivered(
	t *testing.T,
	announcer announce.Started,
	_ *holding,
	_ *holding,
) {
	t.Helper()
	announced(t, announcer)
	require.NoError(t, announcer.Delivered(t.Context(), undelivered(t, announcer)[0]))
}

func nothingHeldAnyMore(
	t *testing.T,
	announcer announce.Started,
	rows *holding,
	_ *holding,
) {
	t.Helper()
	announced(t, announcer)
	rows.spaces = nil
	announced(t, announcer)
}

func TestStarted(t *testing.T) {
	tests := []startedCase{
		{name: "a space where it has something is told", act: once, want: []string{"s1 r1"}},
		{name: "an announcement still waiting is not repeated", act: twiceWhileWaiting, want: []string{"s1 r1"}},
		{name: "a space held in two ways is told once", act: heldTwice, want: []string{"s1 r1", "s2 r2"}},
		{name: "a delivered one is forgotten", act: delivered},
		{name: "a later case is a new event", act: deliveredThenAnnounced, want: []string{"s1 r2"}},
		{name: "a space with nothing left is no longer told", act: nothingHeldAnyMore},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestStarted_CarriesTheSpaceAndWhoKeepsIt(t *testing.T) {
	announcer := announce.New(&counted{}, &holding{spaces: []string{"s1"}})

	announced(t, announcer)

	errand := undelivered(t, announcer)[0]
	assert.Equal(t, "crowbar.started", errand.Event)
	assert.JSONEq(t, `{"space-id":"s1"}`, errand.Payload)
	assert.Equal(t, announcer, errand.From)
}

func TestStarted_TellsWhatItCanAndReportsWhatItCannotRead(t *testing.T) {
	announcer := announce.New(&counted{}, &holding{err: errBroken}, &holding{spaces: []string{"s1"}})

	err := announcer.Announce(t.Context(), demoID)

	require.ErrorIs(t, err, errBroken)
	assert.Len(t, undelivered(t, announcer), 1)
}

func TestStarted_KeepsWhatWaitedWhenASpaceCannotBeRead(t *testing.T) {
	rows := &holding{spaces: []string{"s1", "s2"}}
	announcer := announce.New(&counted{}, rows)
	announced(t, announcer)
	rows.spaces, rows.err = []string{"s3"}, errBroken

	err := announcer.Announce(t.Context(), demoID)

	require.ErrorIs(t, err, errBroken)
	assert.Equal(t, []string{"s1 r1", "s2 r2", "s3 r3"}, receipts(undelivered(t, announcer)))
}
