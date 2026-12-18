package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/internal/spy"
	storerecord "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestPlacementRecord_RoundTripsAPlacement(t *testing.T) {
	for _, placed := range []folder.Placement{
		{Folder: "f", Order: 2},
		{ParentThread: domain.ThreadID("parent"), Order: 1},
		{},
	} {
		record := storerecord.PlacementRecordOf(spy.TestSpace, domain.ThreadID("t"), placed)

		assert.Equal(t, placed, record.Placement())
		assert.Equal(t, "t", record.Thread)
		assert.Equal(t, spy.TestSpace, record.Space)
	}
}
