package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestPutOverwritesValue(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	settings := newSettings(t)
	value := domainsetting.Value{Key: "git.a", Raw: "1"}
	require.NoError(t, settings.Put(ctx, value, []byte("one")))
	value.Raw = "2"

	require.NoError(t, settings.Put(ctx, value, []byte("two")))

	got, err := settings.ByKey(ctx, "git.a", "")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "2", got.Raw)
}

func TestPutLeavesNoRowWhenFactIsRefused(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	settings := newSettings(t)

	require.Error(t, settings.Put(ctx, domainsetting.Value{Key: "git.a", Raw: "1"}, nil))

	got, err := settings.ByKey(ctx, "git.a", "")
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestPutReplacesAResetMarkerEvenWithTheSameRaw(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	settings := newSettings(t)
	require.NoError(t, settings.Put(ctx, domainsetting.Value{Key: "git.a", Reset: true}, []byte("one")))

	require.NoError(t, settings.Put(ctx, domainsetting.Value{Key: "git.a"}, []byte("two")))

	got, err := settings.ByKey(ctx, "git.a", "")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.False(t, got.Reset)
}
