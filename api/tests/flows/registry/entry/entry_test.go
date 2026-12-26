package entry_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestEntryValidate(t *testing.T) {
	tests := []struct {
		name    string
		entry   entry.Entry
		wantErr error
	}{
		{name: "live", entry: entry.Entry{ID: "UF-THR-03", Area: "THR", Destination: entry.DestinationEngine}},
		{name: "retired with reason", entry: entry.Entry{ID: "UF-THR-24", Area: "THR", Destination: entry.DestinationRetired, Retired: "removed"}},
		{name: "bad id", entry: entry.Entry{ID: "THR-3", Area: "THR", Destination: entry.DestinationEngine}, wantErr: kind.ErrInvalidID},
		{name: "area mismatch", entry: entry.Entry{ID: "UF-THR-03", Area: "GIT", Destination: entry.DestinationEngine}, wantErr: entry.ErrAreaMismatch},
		{name: "unknown destination", entry: entry.Entry{ID: "UF-THR-03", Area: "THR", Destination: "mobile"}, wantErr: entry.ErrUnknownDestination},
		{name: "retired without reason", entry: entry.Entry{ID: "UF-GIT-04", Area: "GIT", Destination: entry.DestinationDead}, wantErr: entry.ErrRetiredWithoutReason},
		{name: "reason on live flow", entry: entry.Entry{ID: "UF-THR-03", Area: "THR", Destination: entry.DestinationShell, Retired: "why"}, wantErr: entry.ErrReasonOnLiveFlow},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.entry.Validate(), tc.wantErr)
		})
	}
}
