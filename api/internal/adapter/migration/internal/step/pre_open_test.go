package step

import (
	"testing"

	migratechange "github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/ident"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"

	"github.com/stretchr/testify/assert"
)

func TestPreOpenStep(t *testing.T) {
	step := PreOpen(ChatLedger, ChatLedgerName, 3, Static(migratechange.Plan{}))

	assert.Equal(t, migratestep.PreOpen, step.Phase)
	assert.Equal(t, 3, step.From)
	assert.Equal(t, LegacyLayout, step.To)
	assert.Equal(t, ident.ID{Number: ChatLedger, Name: ChatLedgerName}, step.ID())
	assert.False(t, step.Recurs)
}
