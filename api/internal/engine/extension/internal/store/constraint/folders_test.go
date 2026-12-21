package constraint_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
)

func TestConstraintsRejectCorruptRecord(t *testing.T) {
	records := newMemoryRecords()
	require.NoError(t, records.Save(context.Background(), constraint.Record{Extension: "git", Folders: []byte("{")}))
	store := constraint.New(records)

	_, err := store.Reading.Constraints(context.Background(), "git", "f1")

	require.ErrorContains(t, err, "constraint: decode git")
}
