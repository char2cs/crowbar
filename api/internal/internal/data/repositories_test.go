package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func TestOpenRepositories(t *testing.T) {
	opened, err := stack.Open(t.Context(), testEnv(t), []stack.Step{
		{Name: "adapter", Open: stack.Plain(OpenAdapter)},
		{Name: "repositories", Open: OpenRepositories},
	})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, opened.Close(context.Background())) })

	assert.NotNil(t, opened.Layers.Repos)
}
