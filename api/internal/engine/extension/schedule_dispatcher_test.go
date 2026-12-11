package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
)

func TestScheduleDispatcher(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(t *testing.T, r *rig)
		tick    schedule.Tick
		want    []any
	}{
		{"delivers the timer to the extension", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
		}, schedule.Tick{Extension: demoID, Event: "timer:poll", SpaceID: spaceOne}, []any{"timer:poll"}},
		{"drops the tick of an extension that is off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)
		}, schedule.Tick{Extension: demoID, Event: "timer:poll", SpaceID: spaceOne}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			tt.prepare(t, r)

			extension.NewDispatcher(r.ext).Dispatch(context.Background(), tt.tick)

			require.Equal(t, tt.want, eventNames(r.guest.called("on-event")))
		})
	}
}

func eventNames(
	calls []guestCall,
) (
	names []any,
) {
	for _, call := range calls {
		names = append(names, call.args[1])
	}
	return names
}
