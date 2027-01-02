package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrangement"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/writing"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type fakePorts struct {
	creates []structure.CreateRequest
	moves   []structure.MoveFolderRequest
	orders  []structure.ReorderFolderRequest
	tree    structure.ReadSnapshot
}

func (f *fakePorts) Tree(
	context.Context,
	string,
) (
	structure.ReadSnapshot,
	error,
) {
	return f.tree, nil
}

func (f *fakePorts) Create(
	_ context.Context,
	req structure.CreateRequest,
) (
	tree.Tree,
	error,
) {
	f.creates = append(f.creates, req)
	created := domainfolder.Restore(domainfolder.Folder{ID: req.ID, Space: req.Space}, domainfolder.UserOwner(), "")
	return tree.Load(req.Space, []domainfolder.Folder{created}, nil), nil
}

func (f *fakePorts) Rename(
	context.Context,
	string,
	string,
	string,
) error {
	return nil
}

func (f *fakePorts) MoveFolder(
	_ context.Context,
	req structure.MoveFolderRequest,
) (
	tree.Tree,
	error,
) {
	f.moves = append(f.moves, req)
	return tree.Tree{}, nil
}

func (f *fakePorts) ReorderFolder(
	_ context.Context,
	req structure.ReorderFolderRequest,
) (
	tree.Tree,
	error,
) {
	f.orders = append(f.orders, req)
	return tree.Tree{}, nil
}

func (f *fakePorts) Folder(
	context.Context,
	string,
	string,
) error {
	return nil
}

func (f *fakePorts) Icon(
	context.Context,
	string,
	string,
) (
	[]byte,
	error,
) {
	return nil, nil
}

func TestNewEveryRoleReachesItsPort(t *testing.T) {
	t.Parallel()
	ports := &fakePorts{}
	roles := folder.New(ports, ports, ports, ports, ports, ports, ports)

	_, readErr := roles.Reader.Tree(context.Background(), "s1")
	_, createErr := roles.Writer.Create(context.Background(), writing.CreateInput{Space: "s1", ID: "n", Label: "a"})
	moveErr := roles.Arranger.Move(context.Background(), arrangement.MoveInput{Space: "s1", ID: "n"})

	require.NoError(t, readErr)
	require.NoError(t, createErr)
	require.NoError(t, moveErr)
	require.NoError(t, roles.Arranger.Reorder(context.Background(), arrangement.ReorderInput{Space: "s1", ID: "n", Index: 2}))
	assert.Len(t, ports.creates, 1)
	assert.Equal(t, []structure.MoveFolderRequest{{Space: "s1", ID: "n"}}, ports.moves)
	assert.Equal(t, []structure.ReorderFolderRequest{{Space: "s1", ID: "n", Index: 2}}, ports.orders)
}

func (f *fakePorts) ShownFolder(
	context.Context,
	string,
	string,
) (
	structure.ReadFolder,
	bool,
	error,
) {
	return structure.ReadFolder{}, false, nil
}

func (f *fakePorts) ShownThread(
	context.Context,
	string,
	string,
) (
	structure.ReadThread,
	bool,
	error,
) {
	return structure.ReadThread{}, false, nil
}
