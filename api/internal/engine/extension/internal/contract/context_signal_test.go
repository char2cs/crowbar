package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/event"

	"github.com/stretchr/testify/require"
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
			require.Equal(t, mustOrigin(t, event.OriginKindEvent, tt.signal), built.Origin)
			require.False(t, built.Origin.IsUser())
		})
	}
}
