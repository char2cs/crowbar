package command_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/setting/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/setting/internal/store"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func newSettings(t *testing.T) store.Settings {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	settings, err := store.New(context.Background(), db)
	require.NoError(t, err)
	return settings
}

func TestSetStoresValue(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	settings := newSettings(t)

	require.NoError(t, command.Set(ctx, settings, domainsetting.Value{Key: "git.a", Space: "s1", Raw: "1"}))

	got, err := settings.ByKey(ctx, "git.a", "s1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "1", got.Raw)
}
