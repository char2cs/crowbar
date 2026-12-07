package command_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/setting/internal/command"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestDeleteRemovesKey(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	settings := newSettings(t)
	require.NoError(t, command.Set(ctx, settings, domainsetting.Value{Key: "git.a", Raw: "1"}))

	require.NoError(t, command.Delete(ctx, settings, "git.a"))

	got, err := settings.ByKey(ctx, "git.a", "")
	require.NoError(t, err)
	assert.Nil(t, got)
}
