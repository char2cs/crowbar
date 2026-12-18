package standing_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/standing"
)

func TestBootOwnersStanding(t *testing.T) {
	records := fakeRecords{rows: map[domain.ExtensionID]record.Record{"alpha": {ID: "alpha", Desired: record.DesiredEnabled}}}
	tests := []struct {
		name    string
		records fakeRecords
		want    domain.BootOpStanding
		failure bool
	}{
		{"an enabled extension", records, domain.BootOpStanding{Name: "Alpha", On: true, Approved: true}, false},
		{"a read failure", fakeRecords{err: errRead}, domain.BootOpStanding{}, true},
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
