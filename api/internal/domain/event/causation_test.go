package event_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestCausation_AppendReturnsANewValue(t *testing.T) {
	root := event.Causation{}
	first, err := root.Append("git")
	require.NoError(t, err)
	second, err := first.Append("forge")
	require.NoError(t, err)

	assert.Equal(t, 0, root.Depth())
	assert.Equal(t, []string{"git"}, first.Links())
	assert.Equal(t, []string{"git", "forge"}, second.Links())
}

func TestCausation_AppendsBelowTheDepthCap(t *testing.T) {
	for depth := range event.MaxCausationDepth {
		t.Run(fmt.Sprintf("depth %d", depth), func(t *testing.T) {
			next, err := chainOfDepth(t, depth).Append("one more")
			require.NoError(t, err)
			assert.Equal(t, depth+1, next.Depth())
		})
	}
}

func TestCausation_RefusesAtTheDepthCap(t *testing.T) {
	next, err := chainOfDepth(t, event.MaxCausationDepth).Append("one more")
	require.Error(t, err)
	assert.Equal(t, problem.Conflict, problem.CodeOf(err))
	assert.Equal(t, 0, next.Depth())
}

func chainOfDepth(
	t *testing.T,
	depth int,
) (
	chain event.Causation,
) {
	t.Helper()
	for range depth {
		next, err := chain.Append("link")
		require.NoError(t, err)
		chain = next
	}
	return chain
}

func TestCausation_LinksAreACopy(t *testing.T) {
	chain, err := event.Causation{}.Append("git")
	require.NoError(t, err)
	chain.Links()[0] = "changed"
	assert.Equal(t, []string{"git"}, chain.Links())
}
