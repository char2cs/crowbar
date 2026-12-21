package contract_test

import (
	"bytes"
	"context"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/binding"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type countingStarter struct{ started int }

func (s *countingStarter) Start(
	_ context.Context,
	_ extension.ID,
	_ string,
	_ operation.Kind,
	_ string,
	_ model.FolderKey,
	_ thread.ID,
	_ origin.Origin,
) (
	string,
	error,
) {
	s.started++
	return "op-new", nil
}

type importsRig struct {
	world    *world
	starter  *countingStarter
	statuses *loghost.LogStatuses
	host     wit.Imports
	contract *contract.Contract
}

func newImportsRig(
	t *testing.T,
) (
	rig *importsRig,
) {
	t.Helper()
	rig = &importsRig{world: newWorld(), starter: &countingStarter{}, statuses: loghost.NewLogStatuses(), contract: newContract()}
	rig.host = rig.contract.Imports(gitOwner, binding.ImportPorts{
		Folders: folderport.FoldersPorts{
			Lister: rig.world, Threads: threadReader{world: rig.world}, Spaces: spaceReader{world: rig.world},
		},
		Operations: operationhost.OperationsPorts{Starter: rig.starter},
		Random:     bytes.NewReader([]byte{1, 0, 0, 0, 0, 0, 0, 0}),
		Status:     rig.statuses,
		Directory:  forgeDirectory(),
		Grants:     approved(),
		Providers:  &fakeProviders{},
	})
	return rig
}

func TestImportsSetEveryHostField(t *testing.T) {
	host := newImportsRig(t).host
	fields := reflect.ValueOf(host)

	require.Equal(t, 19, fields.NumField())
	for i := range fields.NumField() {
		require.Falsef(t, fields.Field(i).IsNil(), "host field %s is nil", fields.Type().Field(i).Name)
	}
}

func TestImportsAnswerThroughTheHost(t *testing.T) {
	rig := newImportsRig(t)
	ctx := context.Background()

	now, err := rig.host.WallClock.Now(ctx)
	require.NoError(t, err)
	require.Equal(t, uint64(epoch().Unix()), now.Seconds)

	word, err := rig.host.Random.GetRandomU64(ctx)
	require.NoError(t, err)
	require.Equal(t, uint64(1), word)

	spaces, err := rig.host.Spaces.List(ctx)
	require.NoError(t, err)
	require.Len(t, spaces, 1)
	require.Equal(t, spaceID, spaces[0].Id)

	require.NoError(t, rig.host.Log.Status(ctx, []witabi.Tuple2[wittypes.Tone, string]{{F1: "Ready"}}))
	require.Equal(t, []loghost.LogStatusLine{{Text: "Ready"}}, rig.statuses.Lines(gitOwner))

	catalogue, err := rig.host.Interop.Catalogue(ctx)
	require.NoError(t, err)
	require.Len(t, catalogue, 1)
}

func TestImportsKeepPerCallStateAcrossRepeatedCalls(t *testing.T) {
	rig := newImportsRig(t)
	instance := &fakeInstance{results: []any{witabi.Result[wittypes.ActionResult, wittypes.Error]{}}}
	instance.inspect = func(ctx context.Context) {
		got, err := rig.host.Operations.Start(ctx, "git.merge", "Merge", nil, nil)
		require.NoError(t, err)
		require.False(t, got.Failed)
	}
	exports := rig.exporter.Exports(instance)
	built := rig.contract.Action(sampleCall(), origin.User())

	for range 2 {
		_, err := exports.Action(context.Background(), "a", built, "{}")
		require.NoError(t, err)
	}

	require.Equal(t, 1, rig.starter.started)
}
