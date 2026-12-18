package step

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func TestPreOpenStep(t *testing.T) {
	step := PreOpen(ChatLedger, ChatLedgerName, 3, Static(migrate.Plan{}))

	assert.Equal(t, migrate.PreOpen, step.Phase)
	assert.Equal(t, 3, step.From)
	assert.Equal(t, LegacyLayout, step.To)
	assert.Equal(t, migrate.ID{Number: ChatLedger, Name: ChatLedgerName}, step.ID())
	assert.False(t, step.Recurs)
}
