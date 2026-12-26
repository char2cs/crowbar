package fault_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

func TestRefusalInjectsNothingAndSaysWhy(t *testing.T) {
	errUnsupported := errors.New("unsupported")
	tests := []struct {
		name   string
		on     string
		reason error
	}{
		{name: "the app owns the engine", reason: fault.ErrAppOwnedEngine},
		{name: "any other reason", on: "turn.done", reason: errUnsupported},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := fault.NewRefusal(tc.reason).Inject(context.Background(), tc.on)
			require.ErrorIs(t, err, tc.reason)
		})
	}
}
