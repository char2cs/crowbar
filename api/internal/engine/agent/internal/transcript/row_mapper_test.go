package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestMap_AnEventItDoesNotRecordWritesNothing(
	t *testing.T,
) {
	rows, fx := liveChatRows(t).mapped(model.CanonicalEvent{Kind: model.HookSessionEnd}, hooksSource())
	assert.Empty(t, rows)
	assert.Equal(t, transcript.RowEffects{}, fx)
}
