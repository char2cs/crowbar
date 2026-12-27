package schedule_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule/internal/timer"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
)

var _ timer.Dispatcher = schedule.DispatchFunc(nil)

type dispatchCase struct {
	name string
	tick schedule.Tick
}

func TestDispatchFunc_DispatchHandsTheTickOver(t *testing.T) {
	tests := []dispatchCase{
		{"a timer tick", schedule.Tick{Extension: "git", Event: "timer:poll", Subject: schedule.Subject{SpaceID: "space-1"}}},
		{"an empty tick", schedule.Tick{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c dispatchCase) check(t *testing.T) {
	var got schedule.Tick

	schedule.DispatchFunc(func(
		_ context.Context,
		tick schedule.Tick,
	) {
		got = tick
	}).Dispatch(t.Context(), c.tick)

	require.Equal(t, c.tick, got)
}
