package extension_test

import (
	"context"
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/extension"
)

type storageUsage interface {
	Used(ctx context.Context, owner domainextension.ID) (bytes uint64, err error)
}

var _ storageUsage = (*extension.Usage)(nil)

func TestUsage_CountsEntryValuesAndBlobsPerOwner(t *testing.T) {
	ctx := context.Background()
	r := open(t)
	entries, err := extension.NewEntries(r.db)
	require.NoError(t, err)
	usage := extension.NewUsage(r.db)
	_, err = entries.Set(ctx, git, "a", []byte("12345"), nil)
	require.NoError(t, err)
	_, err = entries.Set(ctx, flow, "a", []byte("123"), nil)
	require.NoError(t, err)
	require.NoError(t, r.blobs.PutBlob(ctx, git, "b", []byte("1234567")))

	tests := []struct {
		name  string
		owner domainextension.ID
		want  uint64
	}{
		{"entries and blobs", git, 12},
		{"entries only", flow, 3},
		{"nothing stored", "none", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			used, err := usage.Used(ctx, tt.owner)

			require.NoError(t, err)
			assert.Equal(t, tt.want, used)
		})
	}
}

func TestUsage_ShrinksWhenDataIsRemoved(t *testing.T) {
	ctx := context.Background()
	r := open(t)
	entries, err := extension.NewEntries(r.db)
	require.NoError(t, err)
	usage := extension.NewUsage(r.db)
	_, err = entries.Set(ctx, git, "a", []byte("12345"), nil)
	require.NoError(t, err)
	require.NoError(t, r.blobs.PutBlob(ctx, git, "b", []byte("123")))

	require.NoError(t, entries.Delete(ctx, git, "a", nil))
	require.NoError(t, r.blobs.DeleteBlob(ctx, git, "b"))

	used, err := usage.Used(ctx, git)
	require.NoError(t, err)
	assert.Zero(t, used)
}
