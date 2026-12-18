package check

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

func TestRequireImportsAcceptsACompleteSet(t *testing.T) {
	require.NoError(t, Provided(dispatch.Imports()))
}

func TestRequireImportsNamesTheFirstMissingImplementation(t *testing.T) {
	complete := dispatch.Imports()
	missingThreads := complete
	missingThreads.Threads = nil
	missingWallClock := complete
	missingWallClock.WallClock = nil
	tests := []struct {
		name    string
		imports wit.Imports
		want    string
	}{
		{name: "empty", imports: wit.Imports{}, want: wit.WallClockID},
		{name: "wall clock", imports: missingWallClock, want: wit.WallClockID},
		{name: "threads", imports: missingThreads, want: wit.ThreadsID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorContains(t, Provided(tt.imports), tt.want)
		})
	}
}
