package blob_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/extension/blob"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
)

var errEntries = errors.New("entries failed")

func entryBytes(
	n uint64,
	err error,
) func(context.Context, domainextension.ID) (uint64, error) {
	return func(
		context.Context,
		domainextension.ID,
	) (
		uint64,
		error,
	) {
		return n, err
	}
}

func TestUsageAddsTheOwnersBlobsToItsEntries(t *testing.T) {
	r := open(t)
	require.NoError(t, r.blobs.PutBlob(t.Context(), git, "b", []byte("1234567")))
	tests := []struct {
		name    string
		entries uint64
		failure error
		want    uint64
	}{
		{name: "both", entries: 5, want: 12},
		{name: "entry failure", failure: errEntries},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := blob.NewUsage(r.db, entryBytes(tt.entries, tt.failure)).Used(t.Context(), git)

			require.ErrorIs(t, err, tt.failure)
			assert.Equal(t, tt.want, got)
		})
	}
}
