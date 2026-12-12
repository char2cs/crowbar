package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

func released(
	id domain.ExtensionID,
	installID string,
) record.Record {
	held := record.New(candidate("1.0.0", "a"))
	held.ID = id
	held.InstallID = installID
	return held
}

func TestRepository_IdentifyAll(t *testing.T) {
	ctx := t.Context()
	backend := newBackend()
	backend.rows["legacy"] = released("legacy", "")
	backend.rows["kept"] = released("kept", "old")
	backend.rows["failed"] = record.Failed("failed", "boom")
	repo := repositoryOn(backend)

	require.NoError(t, repo.IdentifyAll(ctx))

	tests := []struct {
		id   domain.ExtensionID
		want string
	}{
		{"legacy", "install-1"},
		{"kept", "old"},
		{"failed", ""},
	}
	for _, tc := range tests {
		t.Run(string(tc.id), func(t *testing.T) {
			held, err := repo.Find(ctx, tc.id)
			require.NoError(t, err)
			assert.Equal(t, tc.want, held.InstallID)
		})
	}
	assert.Len(t, backend.facts, 1)
}
