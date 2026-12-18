package contract_test

import (
	"bytes"
	"context"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/export/exporttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/operationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interoptest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type countingStarter struct{ started int }

func (s *countingStarter) Start(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	_ operation.Kind,
	_ string,
	_ model.FolderKey,
	_ domain.ThreadID,
	_ domain.Origin,
) (
	string,
	error,
) {
	s.started++
	return "op-new", nil
}

type importsRig struct {
	world    *foldertest.World
	starter  *countingStarter
	statuses *loghost.Statuses
	host     runtime.Host
	contract *contract.Contract
}

func newImportsRig(
	t *testing.T,
) (
	rig *importsRig,
) {
	t.Helper()
	rig = &importsRig{world: foldertest.NewWorld(), starter: &countingStarter{}, statuses: loghost.NewStatuses(), contract: scopetest.NewContract()}
	rig.host = rig.contract.Imports(foldertest.GitOwner, contract.ImportPorts{
		Folders: folderport.Ports{
			Lister: rig.world, Threads: foldertest.ThreadReader{World: rig.world}, Spaces: foldertest.SpaceReader{World: rig.world},
		},
		Operations: operationhost.Ports{Starter: rig.starter},
		Random:     bytes.NewReader([]byte{1, 0, 0, 0, 0, 0, 0, 0}),
		Status:     rig.statuses,
		Directory:  interoptest.ForgeDirectory(),
		Grants:     interoptest.Approved(),
		Providers:  &interoptest.FakeProviders{},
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
	require.Equal(t, uint64(scopetest.Epoch().Unix()), now.Seconds)

	word, err := rig.host.Random.GetRandomU64(ctx)
	require.NoError(t, err)
	require.Equal(t, uint64(1), word)

	spaces, err := rig.host.Spaces.List(ctx)
	require.NoError(t, err)
	require.Len(t, spaces, 1)
	require.Equal(t, foldertest.SpaceID, spaces[0].Id)

	require.NoError(t, rig.host.Log.Status(ctx, []runtime.Tuple2[runtime.Tone, string]{{F1: "Ready"}}))
	require.Equal(t, []loghost.StatusLine{{Text: "Ready"}}, rig.statuses.Lines(foldertest.GitOwner))

	catalogue, err := rig.host.Interop.Catalogue(ctx)
	require.NoError(t, err)
	require.Len(t, catalogue, 1)
}

func TestImportsKeepPerCallStateAcrossRepeatedCalls(t *testing.T) {
	rig := newImportsRig(t)
	instance := &exporttest.FakeInstance{Results: []any{runtime.Result[runtime.ActionResult, runtime.Error]{}}}
	instance.Inspect = func(ctx context.Context) {
		got, err := rig.host.Operations.Start(ctx, "git.merge", "Merge", nil, nil)
		require.NoError(t, err)
		require.False(t, got.Failed)
	}
	exports := rig.contract.Exports(instance)
	built := rig.contract.Action(scopetest.SampleCall(), domain.UserOrigin())

	for range 2 {
		_, err := exports.Action(context.Background(), "a", built, "{}")
		require.NoError(t, err)
	}

	require.Equal(t, 1, rig.starter.started)
}
