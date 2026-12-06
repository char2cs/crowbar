package log_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	buslog "github.com/char2cs/crowbar/api/internal/adapter/log"
)

func TestSignalsAreNeverWritten(t *testing.T) {
	tests := []struct {
		name   string
		signal string
	}{
		{name: "fs", signal: "fs.changed"},
		{name: "decorations", signal: "decorations.changed"},
		{name: "slot", signal: "slot.changed"},
		{name: "timer", signal: "timer"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			l := openLog(t)
			signal := fact("space", 1, epoch())
			signal.Name = tt.signal

			require.ErrorIs(t, l.Append(ctx, signal), buslog.ErrSignal)

			facts, err := l.ReadFrom(ctx, "space", 0, 10)
			require.NoError(t, err)
			require.Empty(t, facts)
		})
	}
}
