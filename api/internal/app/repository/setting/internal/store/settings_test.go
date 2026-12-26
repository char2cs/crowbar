package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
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

func putAll(
	t *testing.T,
	settings store.Settings,
	values []domainsetting.Value,
) {
	t.Helper()
	for _, v := range values {
		require.NoError(t, settings.Put(context.Background(), v, []byte("fact")))
	}
}

func TestByPrefixOrdersBySpaceThenKey(t *testing.T) {
	t.Parallel()

	settings := newSettings(t)
	putAll(t, settings, []domainsetting.Value{
		{Key: "git.b", Raw: "1"},
		{Key: "git.a", Space: "s1", Raw: "2"},
		{Key: "git.a", Raw: "3"},
		{Key: "core.x", Raw: "4"},
	})

	got, err := settings.ByPrefix(context.Background(), "git")

	require.NoError(t, err)
	raws := make([]string, 0, len(got))
	for _, v := range got {
		raws = append(raws, v.Raw)
	}
	assert.Equal(t, []string{"3", "1", "2"}, raws)
}

func TestByKeyMissingIsNil(t *testing.T) {
	t.Parallel()

	got, err := newSettings(t).ByKey(context.Background(), "git.a", "")

	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestNewAddsTheResetColumnAndKeepsStoredValues(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	require.NoError(t, db.Exec(
		"CREATE TABLE settings (id text PRIMARY KEY, key text, prefix text, space text, raw text)",
	).Error)
	require.NoError(t, db.Exec(
		"INSERT INTO settings VALUES (char(0) || 'git.a', 'git.a', 'git', '', 'kept')",
	).Error)

	settings, err := store.New(ctx, db)
	require.NoError(t, err)
	got, err := settings.ByKey(ctx, "git.a", "")

	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, domainsetting.Value{Key: "git.a", Raw: "kept"}, *got)
}
