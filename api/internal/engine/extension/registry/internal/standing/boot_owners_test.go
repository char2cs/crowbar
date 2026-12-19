package standing_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/standing"
)

func TestBootOwnersStanding(t *testing.T) {
	records := fakeRecords{rows: map[domainextension.ID]record.Entry{"alpha": {ID: "alpha", Desired: record.DesiredEnabled}}}
	tests := []struct {
		name    string
		records fakeRecords
		want    domainextension.BootOpStanding
		failure bool
	}{
		{"an enabled extension", records, domainextension.BootOpStanding{Name: "Alpha", On: true, Approved: true}, false},
		{"a read failure", fakeRecords{err: errRead}, domainextension.BootOpStanding{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := standing.NewReader(tt.records, fakeGrants{}, fakeDeclarations{"alpha": declared("Alpha", "", true)})

			got, err := standing.NewBootOwners(reader).Standing(context.Background(), "alpha")

			if tt.failure {
				require.ErrorIs(t, err, errRead)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
