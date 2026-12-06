package registry_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
)

func TestDestination(t *testing.T) {
	tests := []struct {
		name        string
		destination registry.Destination
		wantErr     error
		wantRetired bool
	}{
		{name: "engine", destination: registry.DestinationEngine},
		{name: "git extension", destination: registry.DestinationGit},
		{name: "shell", destination: registry.DestinationShell},
		{name: "cut", destination: registry.DestinationCut, wantRetired: true},
		{name: "dead", destination: registry.DestinationDead, wantRetired: true},
		{name: "retired", destination: registry.DestinationRetired, wantRetired: true},
		{name: "unknown", destination: "mobile", wantErr: registry.ErrUnknownDestination},
		{name: "empty", destination: "", wantErr: registry.ErrUnknownDestination},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.destination.Validate()
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.wantRetired, tc.destination.IsRetired())
		})
	}
}
