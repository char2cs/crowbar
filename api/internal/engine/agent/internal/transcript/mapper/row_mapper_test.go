package mapper_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
)

func TestMap_AnEventItDoesNotRecordWritesNothing(
	t *testing.T,
) {
	rows, fx := LiveChatRows(t).Mapped(canonical.Event{Kind: canonical.HookSessionEnd}, HooksSource())
	assert.Empty(t, rows)
	assert.Equal(t, ingest.Effects{}, fx)
}
