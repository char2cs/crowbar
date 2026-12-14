package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLegacySnapshot_CountsEveryClassAndFate(t *testing.T) {
	snapshot := LegacySnapshot{Rows: []LegacyRow{
		{ID: "a", Class: ClassRepo, Fate: FatePlaced},
		{ID: "b", Class: ClassRepo, Fate: FateRehungToRoot},
		{ID: "c", Class: ClassChat, Fate: FatePlaced},
		{ID: "d", Class: ClassOrphan, Fate: FateDroppedOrphan},
	}}

	assert.Equal(t, map[LegacyClass]int{ClassRepo: 2, ClassChat: 1, ClassOrphan: 1}, snapshot.ClassCounts())
	assert.Equal(t, map[LegacyFate]int{
		FatePlaced: 2, FateRehungToRoot: 1, FateDroppedOrphan: 1,
	}, snapshot.FateCounts())
}
