package migration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
)

func TestLegacySnapshot_CountsEveryClassAndFate(t *testing.T) {
	snapshot := migration.LegacySnapshot{Rows: []migration.LegacyRow{
		{ID: "a", Class: migration.ClassRepo, Fate: migration.FatePlaced},
		{ID: "b", Class: migration.ClassRepo, Fate: migration.FateRehungToRoot},
		{ID: "c", Class: migration.ClassChat, Fate: migration.FatePlaced},
		{ID: "d", Class: migration.ClassOrphan, Fate: migration.FateDroppedOrphan},
	}}

	assert.Equal(t, map[migration.LegacyClass]int{migration.ClassRepo: 2, migration.ClassChat: 1, migration.ClassOrphan: 1}, snapshot.ClassCounts())
	assert.Equal(t, map[migration.LegacyFate]int{
		migration.FatePlaced: 2, migration.FateRehungToRoot: 1, migration.FateDroppedOrphan: 1,
	}, snapshot.FateCounts())
}
