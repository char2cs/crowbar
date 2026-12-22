package ending_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/ending"
)

var errTrapped = errors.New("trapped")

func failWith(
	cause error,
) error {
	return errors.Join(errors.New("ended"), cause)
}

type runCase struct {
	name   string
	hooked bool
	want   error
}

func TestRunEndsWhatTheContextCarries(t *testing.T) {
	tests := []runCase{
		{name: "nothing to end"},
		{name: "the hook hears the cause", hooked: true, want: errTrapped},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (tt runCase) check(t *testing.T) {
	ctx := context.Background()
	if tt.hooked {
		ctx = ending.With(ctx, failWith)
	}

	require.ErrorIs(t, ending.Run(ctx, errTrapped), tt.want)
}
