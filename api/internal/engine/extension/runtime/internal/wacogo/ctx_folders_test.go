package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type foldersSpy struct{ calls []string }

func (spy *foldersSpy) Upsert(
	context.Context,
	FolderSpec,
	*uint64,
) (
	result Result[Folder, Error],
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
	result Result[Unit, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Remove")
	return result, nil
}

func (spy *foldersSpy) List(
	context.Context,
	string,
) (
	result Result[[]Folder, Error],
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
	result Result[string, Error],
	err error,
) {
	spy.calls = append(spy.calls, "AllocatePath")
	return result, nil
}

func (spy *foldersSpy) PutIcon(
	context.Context,
	[]uint8,
) (
	result Result[string, Error],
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
	result Result[Unit, Error],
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
			_, err := ctxFolders{resolve: importsFrom}.Upsert(ctx, *new(FolderSpec), nil)
			return err
		}},
		{name: "Remove", call: func(ctx context.Context) error {
			_, err := ctxFolders{resolve: importsFrom}.Remove(ctx, "", "")
			return err
		}},
		{name: "List", call: func(ctx context.Context) error {
			_, err := ctxFolders{resolve: importsFrom}.List(ctx, "")
			return err
		}},
		{name: "AllocatePath", call: func(ctx context.Context) error {
			_, err := ctxFolders{resolve: importsFrom}.AllocatePath(ctx, "", "")
			return err
		}},
		{name: "PutIcon", call: func(ctx context.Context) error {
			_, err := ctxFolders{resolve: importsFrom}.PutIcon(ctx, nil)
			return err
		}},
		{name: "SetIgnorePatterns", call: func(ctx context.Context) error {
			_, err := ctxFolders{resolve: importsFrom}.SetIgnorePatterns(ctx, "", "", nil)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &foldersSpy{}
			ctx := WithImports(context.Background(), Imports{Folders: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
