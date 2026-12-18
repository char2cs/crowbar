package enabled_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/enabled"
)

func enabling(
	t *testing.T,
	entries ...contribution.Entry,
) *enabled.Contributions {
	t.Helper()
	catalog := contribution.NewCatalog()
	for _, entry := range entries {
		require.NoError(t, catalog.Enable(entry))
	}
	return enabled.New(catalog)
}

func TestContributionsFollowTheCatalog(t *testing.T) {
	catalog := contribution.NewCatalog()
	held := enabled.New(catalog)
	assert.Empty(t, held.Subscribing())

	require.NoError(t, catalog.Enable(contribution.Entry{ID: "alpha"}))
	require.NoError(t, catalog.Enable(contribution.Entry{ID: "beta"}))
	assert.Equal(t, []domain.ExtensionID{"alpha", "beta"}, held.Subscribing())

	catalog.Disable("alpha")
	assert.Equal(t, []domain.ExtensionID{"beta"}, held.Subscribing())
}
