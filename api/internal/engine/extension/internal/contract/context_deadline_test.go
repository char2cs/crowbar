package contract_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
)

func TestWithinCarriesTheDeadlineToTheCall(t *testing.T) {
	tests := []struct {
		name   string
		origin origin.Origin
	}{
		{name: "user action", origin: origin.UserOrigin()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built := newContract().Action(sampleCall(), tt.origin)

			bounded, cancel := contract.Within(context.Background(), built)
			defer cancel()

			deadline, ok := bounded.Deadline()
			require.True(t, ok)
			require.Equal(t, built.Deadline, deadline)
		})
	}
}
