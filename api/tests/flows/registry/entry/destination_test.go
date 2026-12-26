package entry_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
)

func TestDestination(t *testing.T) {
	tests := []struct {
		name        string
		destination entry.Destination
		wantErr     error
		wantRetired bool
	}{
		{name: "engine", destination: entry.DestinationEngine},
		{name: "git extension", destination: entry.DestinationGit},
		{name: "shell", destination: entry.DestinationShell},
		{name: "cut", destination: entry.DestinationCut, wantRetired: true},
		{name: "dead", destination: entry.DestinationDead, wantRetired: true},
		{name: "retired", destination: entry.DestinationRetired, wantRetired: true},
		{name: "unknown", destination: "mobile", wantErr: entry.ErrUnknownDestination},
		{name: "empty", destination: "", wantErr: entry.ErrUnknownDestination},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.destination.Validate()
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.wantRetired, tc.destination.IsRetired())
		})
	}
}
