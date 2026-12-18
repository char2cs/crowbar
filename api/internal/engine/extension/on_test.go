package extension_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestOn(t *testing.T) {
	ctx := context.Background()
	crash := func(
		t *testing.T,
		r *rig,
	) {
		t.Helper()
		r.guest.failure = &runtime.CrashError{Action: "action", Cause: errors.New("trap")}
		require.ErrorIs(t, r.callTimes(t, 1), fault.ErrFailed)
		r.guest.failure = nil
		r.clock.advance(ceiling.CrashBackoffThird)
	}
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
		want bool
	}{
		{"an extension that is not installed is off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
		}, false},
		{"an enabled extension is on", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
		}, true},
		{"a disabled extension is off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			require.NoError(t, r.ext.Disable(ctx, demoID))
		}, false},
		{"one crash within backoff leaves it on", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			crash(t, r)
		}, true},
		{"crashes past the limit turn it off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			for range ceiling.CrashLimit {
				crash(t, r)
			}
		}, false},
		{"a restart after the crashed state turns it on", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			for range ceiling.CrashLimit {
				crash(t, r)
			}
			r.ext.Restart(demoID)
		}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			extension.UseContainmentClock(r.ext, r.clock.Now)
			tt.run(t, r)

			require.Equal(t, tt.want, r.ext.On(demoID))
		})
	}
}
