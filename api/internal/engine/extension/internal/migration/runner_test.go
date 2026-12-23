package migration_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
)

var errNoInstance = errors.New("no instance")

type refusingOpener struct {
	closes int
}

func (o *refusingOpener) Open(
	context.Context,
) (
	instance.Instance,
	error,
) {
	return nil, errNoInstance
}

func (o *refusingOpener) Close(
	context.Context,
) error {
	o.closes++
	return nil
}

func TestRunner_ClosesTheOpenerWhenNoInstanceOpens(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, root.Close()) })
	opener := &refusingOpener{}
	open := func(context.Context, extension.ID) (instance.Opener, error) { return opener, nil }
	runner := migration.NewRunner(open, nil, inflight.New(root), nil, nil)

	err = runner.Run(t.Context(), demoID, 0, 1)

	require.ErrorIs(t, err, errNoInstance)
	require.Equal(t, 1, opener.closes)
}
