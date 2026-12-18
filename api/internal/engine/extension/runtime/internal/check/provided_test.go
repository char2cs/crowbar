package check

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witthreads "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/threads"
	witwallclock "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"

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
		{name: "empty", imports: wit.Imports{}, want: witwallclock.ID},
		{name: "wall clock", imports: missingWallClock, want: witwallclock.ID},
		{name: "threads", imports: missingThreads, want: witthreads.ID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorContains(t, Provided(tt.imports), tt.want)
		})
	}
}
