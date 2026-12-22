package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"

	migratechange "github.com/char2cs/crowbar/api/internal/core/migrate/change"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func TestPreOpenStep(t *testing.T) {
	step := PreOpen(ChatLedger, ChatLedgerName, 3, Static(migratechange.Plan{}))

	assert.Equal(t, migratestep.PreOpen, step.Phase)
	assert.Equal(t, 3, step.From)
	assert.Equal(t, LegacyLayout, step.To)
	assert.Equal(t, migratestep.ID{Number: ChatLedger, Name: ChatLedgerName}, step.ID())
	assert.False(t, step.Recurs)
}
