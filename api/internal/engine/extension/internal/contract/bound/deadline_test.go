package bound_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
)

func TestWithinCarriesTheDeadlineToTheCall(t *testing.T) {
	tests := []struct {
		name   string
		origin domain.Origin
	}{
		{name: "user action", origin: domain.UserOrigin()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built := scopetest.NewContract().Action(scopetest.SampleCall(), tt.origin)

			bounded, cancel := bound.Within(context.Background(), built)
			defer cancel()

			deadline, ok := bounded.Deadline()
			require.True(t, ok)
			require.Equal(t, built.Deadline, deadline)
		})
	}
}
