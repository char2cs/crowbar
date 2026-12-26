package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	storerecord "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestPlacementRecord_RoundTripsAPlacement(t *testing.T) {
	for _, placed := range []folder.Placement{
		{Folder: "f", Order: 2},
		{ParentThread: thread.ID("parent"), Order: 1},
		{},
	} {
		record := storerecord.PlacementRecordOf(TestSpace, thread.ID("t"), placed)

		assert.Equal(t, placed, record.Placement())
		assert.Equal(t, "t", record.Thread)
		assert.Equal(t, TestSpace, record.Space)
	}
}
