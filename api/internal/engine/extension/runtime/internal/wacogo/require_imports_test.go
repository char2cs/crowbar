package wacogo

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRequireImportsAcceptsACompleteSet(t *testing.T) {
	require.NoError(t, requireImports(dispatchImports()))
}

func TestRequireImportsNamesTheFirstMissingImplementation(t *testing.T) {
	complete := dispatchImports()
	missingThreads := complete
	missingThreads.Threads = nil
	missingWallClock := complete
	missingWallClock.WallClock = nil
	tests := []struct {
		name    string
		imports Imports
		want    string
	}{
		{name: "empty", imports: Imports{}, want: WallClockID},
		{name: "wall clock", imports: missingWallClock, want: WallClockID},
		{name: "threads", imports: missingThreads, want: ThreadsID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorContains(t, requireImports(tt.imports), tt.want)
		})
	}
}
