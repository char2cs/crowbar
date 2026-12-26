package standing_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/profile"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/standing"
)

func TestCallDirectoryStanding(t *testing.T) {
	enabled := fakeRecords{rows: map[domainextension.ID]record.Entry{"alpha": {ID: "alpha", Desired: record.DesiredEnabled}}}
	tests := []struct {
		name    string
		records fakeRecords
		want    domainextension.ExtcallStanding
		failure error
	}{
		{"an enabled extension", enabled, domainextension.ExtcallStanding{Name: "Alpha", Description: "does things", Enabled: true, Granted: true}, nil},
		{"a read failure", fakeRecords{err: errRead}, domainextension.ExtcallStanding{}, errRead},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := profile.NewReader(fakeRegistrations{tt.records, fakeGrants{held: map[domainextension.ID][]grant.Grant{"alpha": {{Capability: grant.MCP, State: grant.Approved}}}}, fakeDeclarations{"alpha": declared("Alpha", "does things")}})

			got, err := standing.NewCallDirectory(reader).Standing(context.Background(), "alpha")

			require.ErrorIs(t, err, tt.failure)
			assert.Equal(t, tt.want, got)
		})
	}
}
