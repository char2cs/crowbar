package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestSignalContext(t *testing.T) {
	tests := []struct {
		name   string
		signal string
	}{
		{name: "signal origin is the signal name", signal: "fs.changed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built, err := newContract().Signal(sampleCall(), tt.signal)

			require.NoError(t, err)
			require.Equal(t, mustOrigin(t, domain.OriginKindEvent, tt.signal), built.Origin)
			require.False(t, built.Origin.IsUser())
		})
	}
}
