package reading_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model/folderargument"
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var errBoom = errors.New("boom")

type fakeReads struct {
	snapshot structure.ReadSnapshot
	err      error
}

func (f fakeReads) Tree(
	context.Context,
	string,
) (
	structure.ReadSnapshot,
	error,
) {
	return f.snapshot, f.err
}

type fakeIcons struct {
	images map[string][]byte
}

func (f fakeIcons) Icon(
	_ context.Context,
	_ string,
	id string,
) (
	[]byte,
	error,
) {
	image, found := f.images[id]
	if !found {
		return nil, problem.ErrNotFound
	}
	return image, nil
}

func TestTreeMapsTheSnapshot(t *testing.T) {
	t.Parallel()
	reads := fakeReads{snapshot: structure.ReadSnapshot{
		Space:   "s1",
		Rev:     7,
		Offsets: structure.ReadOffsets{Folders: 11, Threads: 13},
		Folders: []structure.ReadFolder{
			{
				Folder:       domainfolder.Folder{ID: "repo", Space: "s1"},
				OwnerEnabled: true,
				FileWrite:    structure.ReadFileWrite{Denied: true, Reason: "locked"},
			},
			{Folder: domainfolder.Folder{ID: "group", Space: "s1"}, Working: true},
		},
		Threads: []structure.ReadThread{
			{ID: "t2", Placement: domainfolder.Placement{Folder: "group", Order: 2}},
			{ID: "t1", Placement: domainfolder.Placement{Folder: "group", Order: 2}},
			{ID: "t0", Placement: domainfolder.Placement{Folder: "repo", Order: 1}},
		},
	}}

	got, err := reading.New(reads, fakeIcons{}).Tree(context.Background(), "s1")

	require.NoError(t, err)
	working := map[string]bool{}
	for _, view := range got.Tree.Folders {
		working[view.ID] = view.Working
	}
	assert.Equal(t, map[string]bool{"repo": false, "group": true}, working)
	assert.Equal(t, int64(7), got.Rev)
	assert.Equal(t, structure.ReadOffsets{Folders: 11, Threads: 13}, got.Offsets)
	assert.Equal(t, "s1", got.Tree.Space)
	byID := map[string]folderview.View{}
	for _, view := range got.Tree.Folders {
		byID[view.ID] = view
	}
	require.Len(t, byID, 2)
	assert.True(t, byID["repo"].Enabled)
	assert.Equal(t, folderview.WriteDenyView{Denied: true, Reason: "locked"}, byID["repo"].WriteDeny)
	assert.True(t, byID["group"].Enabled)
	order := []string{}
	for _, view := range got.Tree.Threads {
		order = append(order, view.Thread)
	}
	assert.Equal(t, []string{"t0", "t1", "t2"}, order)
}

func TestTreeRefusals(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		space string
		fail  error
		want  error
	}{
		{"space required", "", nil, folderargument.ErrSpaceRequired},
		{"read fails", "s1", errBoom, errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := reading.New(fakeReads{err: tc.fail}, fakeIcons{}).Tree(context.Background(), tc.space)

			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestIcon(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		space     string
		id        string
		wantImage []byte
		wantErr   error
	}{
		{name: "image of the folder", space: "s1", id: "repo", wantImage: []byte("png")},
		{name: "folder without an image", space: "s1", id: "other", wantErr: problem.ErrNotFound},
		{name: "space required", id: "repo", wantErr: folderargument.ErrSpaceRequired},
		{name: "id required", space: "s1", wantErr: folderargument.ErrIDRequired},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			icons := fakeIcons{images: map[string][]byte{"repo": []byte("png")}}

			got, err := reading.New(fakeReads{}, icons).Icon(context.Background(), tc.space, tc.id)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.wantImage, got)
		})
	}
}

func (f fakeReads) ShownFolder(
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

func (f fakeReads) ShownThread(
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
