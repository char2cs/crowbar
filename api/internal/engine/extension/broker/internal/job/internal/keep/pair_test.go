package keep_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
)

func TestPair_KeepsOutputAndLogApart(t *testing.T) {
	shelf := shelved(t)
	kept := opened(t, shelf, "a/../b")

	_, err := kept.Output().Write([]byte("out"))
	require.NoError(t, err)
	_, err = kept.Log().Write([]byte("log!"))
	require.NoError(t, err)

	assert.Equal(t, "out", content(t, shelf, "a/../b", work.Output), "while it runs")
	output, log, err := kept.Close()
	require.NoError(t, err)
	assert.Equal(t, []int64{3, 4}, []int64{output, log})
	assert.Equal(t, "out", content(t, shelf, "a/../b", work.Output))
	assert.Equal(t, "log!", content(t, shelf, "a/../b", work.Log))
}
