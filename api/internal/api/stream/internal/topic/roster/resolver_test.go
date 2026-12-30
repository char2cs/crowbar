package roster_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/file"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/roster"
	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeDirectories struct {
	held map[string]string
	err  error
}

func (f fakeDirectories) lookup(
	id string,
) (
	string,
	error,
) {
	if f.err != nil {
		return "", f.err
	}
	dir, found := f.held[id]
	if !found {
		return "", problem.ErrNotFound
	}
	return dir, nil
}

func (f fakeDirectories) Cwd(
	_ context.Context,
	id string,
) (
	string,
	error,
) {
	return f.lookup(id)
}

func (f fakeDirectories) Root(
	_ context.Context,
	id string,
) (
	string,
	error,
) {
	return f.lookup(id)
}

func (f fakeDirectories) RowPlace(
	_ context.Context,
	id string,
) (
	folderplace.Place,
	error,
) {
	root, err := f.lookup(id)
	return folderplace.Place{Root: root}, err
}

func TestResolver_LocatesAThreadASpaceOrARow(t *testing.T) {
	boom := errors.New("boom")
	threads := map[string]string{"t1": "/w/feat"}
	spaces := map[string]string{"s1": "/w"}
	rows := fakeDirectories{held: map[string]string{"r1": "/w/row"}}
	tests := []struct {
		name    string
		threads fakeDirectories
		spaces  fakeDirectories
		id      string
		want    file.Location
		err     error
	}{
		{name: "a thread is where it works", id: "t1", want: file.Location{Thread: true, Root: "/w/feat"}},
		{name: "a space is its root", id: "s1", want: file.Location{Root: "/w"}},
		{name: "a row is where its directory is", id: "r1", want: file.Location{Row: true, Root: "/w/row"}},
		{name: "an unknown id is not found", id: "nope", err: problem.ErrNotFound},
		{name: "a failing thread lookup fails", id: "s1", threads: fakeDirectories{err: boom}, err: boom},
		{name: "a failing space lookup fails", id: "s1", spaces: fakeDirectories{err: boom}, err: boom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.threads.held, tt.spaces.held = threads, spaces

			got, err := roster.NewResolver(tt.threads, tt.spaces, rows).Locate(t.Context(), tt.id)

			require.ErrorIs(t, err, tt.err)
			assert.Equal(t, tt.want, got)
		})
	}
}
