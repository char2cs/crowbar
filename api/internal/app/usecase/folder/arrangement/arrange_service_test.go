package arrangement_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model/folderargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrangement"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

var errBoom = errors.New("boom")

type fakeMoves struct {
	requests []structure.MoveFolderRequest
	err      error
}

func (f *fakeMoves) MoveFolder(
	_ context.Context,
	req structure.MoveFolderRequest,
) (
	tree.Tree,
	error,
) {
	f.requests = append(f.requests, req)
	return tree.Tree{}, f.err
}

type fakeOrders struct {
	requests []structure.ReorderFolderRequest
	err      error
}

func (f *fakeOrders) ReorderFolder(
	_ context.Context,
	req structure.ReorderFolderRequest,
) (
	tree.Tree,
	error,
) {
	f.requests = append(f.requests, req)
	return tree.Tree{}, f.err
}

type fakeDeletes struct {
	deleted []string
	err     error
}

func (f *fakeDeletes) Folder(
	_ context.Context,
	_ string,
	id string,
) error {
	f.deleted = append(f.deleted, id)
	return f.err
}

func TestMove(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   arrangement.MoveInput
		fail error
		want error
		sent []structure.MoveFolderRequest
	}{
		{
			name: "moves", in: arrangement.MoveInput{Space: "s1", ID: "a", Parent: "b", Index: 3},
			sent: []structure.MoveFolderRequest{{Space: "s1", ID: "a", Parent: "b", Index: 3}},
		},
		{name: "space required", in: arrangement.MoveInput{ID: "a"}, want: folderargument.ErrSpaceRequired},
		{name: "id required", in: arrangement.MoveInput{Space: "s1"}, want: folderargument.ErrIDRequired},
		{name: "index negative", in: arrangement.MoveInput{Space: "s1", ID: "a", Index: -2}, want: folderargument.ErrIndexInvalid},
		{
			name: "flow refuses", in: arrangement.MoveInput{Space: "s1", ID: "a"}, fail: errBoom, want: errBoom,
			sent: []structure.MoveFolderRequest{{Space: "s1", ID: "a"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			moves := &fakeMoves{err: tc.fail}

			err := arrangement.New(moves, &fakeOrders{}, &fakeDeletes{}).Move(context.Background(), tc.in)

			require.ErrorIs(t, err, tc.want)
			assert.Equal(t, tc.sent, moves.requests)
		})
	}
}

func TestReorder(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   arrangement.ReorderInput
		fail error
		want error
		sent []structure.ReorderFolderRequest
	}{
		{
			name: "reorders", in: arrangement.ReorderInput{Space: "s1", ID: "a", Index: 3},
			sent: []structure.ReorderFolderRequest{{Space: "s1", ID: "a", Index: 3}},
		},
		{name: "id required", in: arrangement.ReorderInput{Space: "s1"}, want: folderargument.ErrIDRequired},
		{name: "index negative", in: arrangement.ReorderInput{Space: "s1", ID: "a", Index: -2}, want: folderargument.ErrIndexInvalid},
		{
			name: "flow refuses", in: arrangement.ReorderInput{Space: "s1", ID: "a"}, fail: errBoom, want: errBoom,
			sent: []structure.ReorderFolderRequest{{Space: "s1", ID: "a"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			orders := &fakeOrders{err: tc.fail}

			err := arrangement.New(&fakeMoves{}, orders, &fakeDeletes{}).Reorder(context.Background(), tc.in)

			require.ErrorIs(t, err, tc.want)
			assert.Equal(t, tc.sent, orders.requests)
		})
	}
}

func TestDelete(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		space       string
		id          string
		fail        error
		wantDeleted []string
		wantErr     error
	}{
		{name: "deletes", space: "s1", id: "group", wantDeleted: []string{"group"}},
		{name: "space required", id: "group", wantErr: folderargument.ErrSpaceRequired},
		{name: "id required", space: "s1", wantErr: folderargument.ErrIDRequired},
		{name: "flow refuses", space: "s1", id: "repo", fail: errBoom, wantDeleted: []string{"repo"}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			deletes := &fakeDeletes{err: tc.fail}

			err := arrangement.New(&fakeMoves{}, &fakeOrders{}, deletes).Delete(context.Background(), tc.space, tc.id)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.wantDeleted, deletes.deleted)
		})
	}
}
