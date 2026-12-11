package slot_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestPullAcceptsKnownModes(t *testing.T) {
	tests := []struct {
		name string
		mode string
		want slot.Mode
	}{
		{"new", "new", slot.ModeNew},
		{"import", "import", slot.ModeImport},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, readyAnswers(t), &fakeClock{})

			got, err := r.flow.Pull(t.Context(), slot.Query{Space: spaceID, Mode: tc.mode})

			require.NoError(t, err)
			require.Len(t, got, 3)
			require.Equal(t, tc.want, r.caller.calledWith(flowExt).Mode)
		})
	}
}

func TestPullRefusesUnknownModes(t *testing.T) {
	tests := []struct {
		name string
		mode string
	}{
		{"unknown", "fork"},
		{"empty", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, readyAnswers(t), &fakeClock{})

			got, err := r.flow.Pull(t.Context(), slot.Query{Space: spaceID, Mode: tc.mode})

			require.ErrorIs(t, err, slot.ErrUnknownMode)
			require.Equal(t, problem.InvalidArgument, slot.ErrUnknownMode.Code)
			require.Nil(t, got)
			require.Empty(t, r.caller.called())
		})
	}
}
