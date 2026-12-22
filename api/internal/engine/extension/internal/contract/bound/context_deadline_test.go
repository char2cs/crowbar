package bound_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
)

func TestWithinCarriesTheDeadlineToTheCall(t *testing.T) {
	tests := []struct {
		name   string
		origin event.Origin
	}{
		{name: "user action", origin: event.UserOrigin()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built := contextFor(tt.origin)

			bounded, cancel := bound.Within(context.Background(), built)
			defer cancel()

			deadline, ok := bounded.Deadline()
			require.True(t, ok)
			require.Equal(t, built.Deadline, deadline)
		})
	}
}
