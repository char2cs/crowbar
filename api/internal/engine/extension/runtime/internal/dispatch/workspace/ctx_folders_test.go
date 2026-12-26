package workspace

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type foldersSpy struct{ calls []string }

func (spy *foldersSpy) Upsert(
	context.Context,
	wittypes.FolderSpec,
	*uint64,
) (
	result witabi.Result[wittypes.Folder, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Upsert")
	return result, nil
}

func (spy *foldersSpy) Remove(
	context.Context,
	string,
	string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Remove")
	return result, nil
}

func (spy *foldersSpy) List(
	context.Context,
	string,
) (
	result witabi.Result[[]wittypes.Folder, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "List")
	return result, nil
}

func (spy *foldersSpy) AllocatePath(
	context.Context,
	string,
	string,
) (
	result witabi.Result[string, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "AllocatePath")
	return result, nil
}

func (spy *foldersSpy) PutIcon(
	context.Context,
	[]uint8,
) (
	result witabi.Result[string, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "PutIcon")
	return result, nil
}

func (spy *foldersSpy) SetIgnorePatterns(
	context.Context,
	string,
	string,
	[]string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "SetIgnorePatterns")
	return result, nil
}

func TestCtxFoldersForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Upsert", call: func(ctx context.Context) error {
			_, err := ctxFolders{resolve: scope.From}.Upsert(ctx, *new(wittypes.FolderSpec), nil)
			return err
		}},
		{name: "Remove", call: func(ctx context.Context) error {
			_, err := ctxFolders{resolve: scope.From}.Remove(ctx, "", "")
			return err
		}},
		{name: "List", call: func(ctx context.Context) error {
			_, err := ctxFolders{resolve: scope.From}.List(ctx, "")
			return err
		}},
		{name: "AllocatePath", call: func(ctx context.Context) error {
			_, err := ctxFolders{resolve: scope.From}.AllocatePath(ctx, "", "")
			return err
		}},
		{name: "PutIcon", call: func(ctx context.Context) error {
			_, err := ctxFolders{resolve: scope.From}.PutIcon(ctx, nil)
			return err
		}},
		{name: "SetIgnorePatterns", call: func(ctx context.Context) error {
			_, err := ctxFolders{resolve: scope.From}.SetIgnorePatterns(ctx, "", "", nil)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &foldersSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Folders: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
