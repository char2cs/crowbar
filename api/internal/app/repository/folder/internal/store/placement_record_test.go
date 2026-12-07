package store_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestPlacementRecord_RoundTripsAPlacement(t *testing.T) {
	for _, placed := range []folder.Placement{
		{Folder: "f", Order: 2},
		{ParentThread: domain.ThreadID("parent"), Order: 1},
		{},
	} {
		record := store.PlacementRecordOf(testSpace, domain.ThreadID("t"), placed)

		assert.Equal(t, placed, record.Placement())
		assert.Equal(t, "t", record.Thread)
		assert.Equal(t, testSpace, record.Space)
	}
}
