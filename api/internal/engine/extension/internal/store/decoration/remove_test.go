package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRemovalIsOneRevisionPerSpace(t *testing.T) {
	store, backing := newStore()
	seed(t, store)
	before := backing.revisions[spaceOne]

	require.NoError(t, store.DeleteExtension(context.Background(), gitOwner))

	require.Equal(t, before+1, backing.revisions[spaceOne])
	require.Equal(t, before+1, changeOf(t, backing.facts[len(backing.facts)-2]).Revision)
}
