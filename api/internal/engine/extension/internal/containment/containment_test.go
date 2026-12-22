package containment_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	wasmcrash "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
)

func TestADeadCallEndsBeforeItsStateChangeIsTold(t *testing.T) {
	errEnding := errors.New("ending failed")
	tests := []struct {
		name   string
		ending error
	}{
		{name: "the ending succeeds"},
		{name: "the ending's failure is reported", ending: errEnding},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var order []string
			c := containment.New((&fakeClock{}).Now, func(extension.ID, crash.State) {
				order = append(order, "told")
			})
			ctx := containment.WithEnding(context.Background(), func(error) error {
				order = append(order, "ended")
				return tt.ending
			})

			_, err := c.Runner.Run(ctx, git, func(context.Context) ([]any, error) {
				return nil, &wasmcrash.Error{Action: "call", Cause: errors.New("unreachable")}
			})

			require.Equal(t, []string{"ended", "told"}, order)
			require.ErrorContains(t, err, "unreachable")
			if tt.ending != nil {
				require.ErrorIs(t, err, tt.ending)
			}
		})
	}
}
