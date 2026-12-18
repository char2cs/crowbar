package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
)

func TestMap_AnEventItDoesNotRecordWritesNothing(
	t *testing.T,
) {
	rows, fx := mapfix.LiveChatRows(t).Mapped(model.CanonicalEvent{Kind: model.HookSessionEnd}, mapfix.HooksSource())
	assert.Empty(t, rows)
	assert.Equal(t, row.Effects{}, fx)
}
