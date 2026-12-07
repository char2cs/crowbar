package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestRemoveDeletesAllScopesOfKey(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	settings := newSettings(t)
	putAll(t, settings, []domainsetting.Value{
		{Key: "git.a", Raw: "1"},
		{Key: "git.a", Space: "s1", Raw: "2"},
		{Key: "git.b", Raw: "3"},
	})

	require.NoError(t, settings.Remove(ctx, "git.a"))

	left, err := settings.ByPrefix(ctx, "git")
	require.NoError(t, err)
	require.Len(t, left, 1)
	assert.Equal(t, domainsetting.Key("git.b"), left[0].Key)
}
