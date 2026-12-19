package snapshot

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
)

func TestLegacySnapshot_CountsEveryClassAndFate(t *testing.T) {
	snapshot := Snapshot{Rows: []row.Row{
		{ID: "a", Class: row.ClassRepo, Fate: row.FatePlaced},
		{ID: "b", Class: row.ClassRepo, Fate: row.FateRehungToRoot},
		{ID: "c", Class: row.ClassChat, Fate: row.FatePlaced},
		{ID: "d", Class: row.ClassOrphan, Fate: row.FateDroppedOrphan},
	}}

	assert.Equal(t, map[row.Class]int{row.ClassRepo: 2, row.ClassChat: 1, row.ClassOrphan: 1}, snapshot.ClassCounts())
	assert.Equal(t, map[row.Fate]int{
		row.FatePlaced: 2, row.FateRehungToRoot: 1, row.FateDroppedOrphan: 1,
	}, snapshot.FateCounts())
}
