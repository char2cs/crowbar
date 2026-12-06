package registry_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestEntryValidate(t *testing.T) {
	tests := []struct {
		name    string
		entry   registry.Entry
		wantErr error
	}{
		{name: "live", entry: registry.Entry{ID: "UF-THR-03", Area: "THR", Destination: registry.DestinationEngine}},
		{name: "retired with reason", entry: registry.Entry{ID: "UF-THR-24", Area: "THR", Destination: registry.DestinationRetired, Retired: "removed"}},
		{name: "bad id", entry: registry.Entry{ID: "THR-3", Area: "THR", Destination: registry.DestinationEngine}, wantErr: scenario.ErrInvalidID},
		{name: "area mismatch", entry: registry.Entry{ID: "UF-THR-03", Area: "GIT", Destination: registry.DestinationEngine}, wantErr: registry.ErrAreaMismatch},
		{name: "unknown destination", entry: registry.Entry{ID: "UF-THR-03", Area: "THR", Destination: "mobile"}, wantErr: registry.ErrUnknownDestination},
		{name: "retired without reason", entry: registry.Entry{ID: "UF-GIT-04", Area: "GIT", Destination: registry.DestinationDead}, wantErr: registry.ErrRetiredWithoutReason},
		{name: "reason on live flow", entry: registry.Entry{ID: "UF-THR-03", Area: "THR", Destination: registry.DestinationShell, Retired: "why"}, wantErr: registry.ErrReasonOnLiveFlow},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.entry.Validate(), tc.wantErr)
		})
	}
}
