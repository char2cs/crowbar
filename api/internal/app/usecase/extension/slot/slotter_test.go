package slot_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	extensionslot "github.com/char2cs/crowbar/api/internal/app/usecase/extension/slot"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestSlotsMapsErrorsToProblems(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		space  string
		slot   string
		pulled error
		want   problem.Code
		called bool
	}{
		{name: "unknown slot", space: "s1", slot: "nope", want: problem.NotFound},
		{name: "missing space", space: "", slot: "new-thread.footer", want: problem.InvalidArgument},
		{name: "missing folder", space: "s1", slot: "new-thread.footer", pulled: slot.ErrUnknownFolder, want: problem.InvalidArgument, called: true},
		{name: "bad mode", space: "s1", slot: "new-thread.footer", pulled: slot.ErrUnknownMode, want: problem.InvalidArgument, called: true},
		{name: "other failure", space: "s1", slot: "new-thread.footer", pulled: errors.New("boom"), want: problem.Internal, called: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			puller := &fakePuller{err: tc.pulled}

			_, err := extensionslot.New(puller).Slots(context.Background(), tc.space, "f1", tc.slot, "new")

			require.Error(t, err)
			assert.Equal(t, tc.want, problem.CodeOf(err))
			assert.Equal(t, tc.called, len(puller.queries) == 1)
		})
	}
}
