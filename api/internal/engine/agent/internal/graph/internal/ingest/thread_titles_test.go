package ingest_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/ingest"
)

func TestThreadTitles_RenameThreadStoresTheTitle(t *testing.T) {
	var stored []string
	titles := ingest.NewThreadTitles(func(
		_ context.Context,
		threadID string,
		title string,
		source string,
	) error {
		stored = append(stored, threadID, title, source)
		return nil
	})

	require.NoError(t, titles.RenameThread(t.Context(), "t1", "A title", "user"))

	assert.Equal(t, []string{"t1", "A title", "user"}, stored)
}
