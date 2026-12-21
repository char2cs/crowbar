package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrator"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
)

type runningPool struct{}

func (runningPool) Exclusive(
	ctx context.Context,
	_ extension.ID,
	run func(ctx context.Context) error,
) error {
	return run(ctx)
}

type runningStorage struct{}

func (runningStorage) Transact(
	ctx context.Context,
	_ extension.ID,
	run func(ctx context.Context) error,
) error {
	return run(ctx)
}

type keptSwap struct{}

func (keptSwap) Restore(
	context.Context,
	extension.ID,
) (
	restored bool,
	err error,
) {
	return false, nil
}

func TestCallingExportsRunTheGuestUnderTheCallContext(t *testing.T) {
	instance := &namedInstance{results: []any{witabi.Result[witabi.Unit, string]{}}}
	built := newContract().Scoping.Action(sampleCall(), origin.User())

	err := newContract().Calling.Exports(instance).Lifecycle.Activate(context.Background(), built)

	require.NoError(t, err)
	require.Equal(t, []string{"activate"}, instance.exports)
}

func TestCallingMigratorMigratesTheInstance(t *testing.T) {
	instance := &namedInstance{results: []any{witabi.Result[witabi.Unit, string]{}}}
	migrating := newContract().Calling.Migrator(runningPool{}, runningStorage{}, keptSwap{})

	restored, err := migrating.Migrate(context.Background(), migrator.ExportMigrateRequest{Extension: "git", From: 3, Instance: instance})

	require.NoError(t, err)
	require.False(t, restored)
	require.Equal(t, []string{"migrate"}, instance.exports)
}

type namedInstance struct {
	results []any
	exports []string
}

func (i *namedInstance) Call(
	_ context.Context,
	export string,
	_ ...any,
) (
	results []any,
	err error,
) {
	i.exports = append(i.exports, export)
	return i.results, nil
}

func (i *namedInstance) Usage() guest.Usage { return guest.Usage{} }

func (i *namedInstance) Close(context.Context) error { return nil }
