package snapshot

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLegacySnapshot_CountsEveryClassAndFate(t *testing.T) {
	snapshot := Snapshot{Rows: []Row{
		{ID: "a", Class: ClassRepo, Fate: FatePlaced},
		{ID: "b", Class: ClassRepo, Fate: FateRehungToRoot},
		{ID: "c", Class: ClassChat, Fate: FatePlaced},
		{ID: "d", Class: ClassOrphan, Fate: FateDroppedOrphan},
	}}

	assert.Equal(t, map[Class]int{ClassRepo: 2, ClassChat: 1, ClassOrphan: 1}, snapshot.ClassCounts())
	assert.Equal(t, map[Fate]int{
		FatePlaced: 2, FateRehungToRoot: 1, FateDroppedOrphan: 1,
	}, snapshot.FateCounts())
}
