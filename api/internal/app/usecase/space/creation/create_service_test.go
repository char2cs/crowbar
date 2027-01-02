package creation_test

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/spaceargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/creation"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

type world struct {
	spaces     []domainspace.Space
	resolveErr error
	resolves   []string
	links      map[string]string
	creates    int
}

func (w *world) Create(
	_ context.Context,
	id string,
	name string,
	root string,
	theme string,
) (
	created domainspace.Space,
	err error,
) {
	w.creates++
	if at := w.indexOf(id); at >= 0 {
		return w.spaces[at], nil
	}
	created = domainspace.Space{ID: id, Name: name, Root: root, Order: len(w.spaces), Theme: theme}
	w.spaces = append(w.spaces, created)
	return created, nil
}

func (w *world) Resolve(
	path string,
) (
	resolved string,
	err error,
) {
	w.resolves = append(w.resolves, path)
	return cmp.Or(w.links[path], path), w.resolveErr
}

func (w *world) indexOf(
	id string,
) int {
	for at, held := range w.spaces {
		if held.ID == id {
			return at
		}
	}
	return -1
}

func TestCreateRefusesAnEmptyID(t *testing.T) {
	t.Parallel()

	_, err := creation.New(&world{}, &world{}).Create(context.Background(), "", "Work", "/work", "")

	require.ErrorIs(t, err, spaceargument.ErrIDEmpty)
}

func TestCreateSavesTheTrimmedSpaceRecord(t *testing.T) {
	t.Parallel()

	w := &world{}

	created, err := creation.New(w, w).Create(context.Background(), "s1", "  Work  ", "/work", "")

	require.NoError(t, err)
	assert.Equal(t, "Work", created.Name)
	assert.Equal(t, "/work", created.Root)
	assert.Equal(t, []string{"/work"}, w.resolves)
}

func TestCreateStoresTheRootWithItsLinksResolved(t *testing.T) {
	t.Parallel()

	w := &world{links: map[string]string{"/home/me/code": "/disk/code"}}

	created, err := creation.New(w, w).Create(context.Background(), "s1", "Work", "/home/me/code", "")

	require.NoError(t, err)
	assert.Equal(t, "/disk/code", created.Root)
}

func TestCreateRepeatReturnsTheFirstResult(t *testing.T) {
	t.Parallel()

	w := &world{}
	rigged := creation.New(w, w)
	first, err := rigged.Create(context.Background(), "s1", "Work", "/work", "")
	require.NoError(t, err)

	again, err := rigged.Create(context.Background(), "s1", "Other", "/work", "")

	require.NoError(t, err)
	assert.Equal(t, first, again)
}

func TestCreateRefusals(t *testing.T) {
	t.Parallel()

	unreadable := errors.New("denied")
	tests := []struct {
		name    string
		input   [2]string
		statErr error
		want    error
	}{
		{"blank name", [2]string{"  ", "/work"}, nil, spaceargument.ErrNameEmpty},
		{"relative root", [2]string{"Work", "work"}, nil, creation.ErrRootNotAbsolute},
		{"missing root", [2]string{"Work", "/work"}, fs.ErrNotExist, creation.ErrFolderNotFound},
		{"unreadable root", [2]string{"Work", "/work"}, unreadable, unreadable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			w := &world{resolveErr: tc.statErr}

			_, err := creation.New(w, w).Create(context.Background(), "s1", tc.input[0], tc.input[1], "")

			require.ErrorIs(t, err, tc.want)
			assert.Zero(t, w.creates)
		})
	}
}
