package space_test

import (
	"context"
	"errors"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/space"
)

func TestCreateSavesTheTrimmedSpaceRecord(t *testing.T) {
	t.Parallel()

	w := &world{}

	created, err := newRig(t, w).Create(context.Background(), "s1", "  Work  ", "/work")

	require.NoError(t, err)
	assert.Equal(t, "Work", created.Name)
	assert.Equal(t, "/work", created.Root)
	assert.Equal(t, []string{"/work"}, w.stats)
}

func TestCreateRepeatReturnsTheFirstResult(t *testing.T) {
	t.Parallel()

	rigged := newRig(t, &world{})
	first, err := rigged.Create(context.Background(), "s1", "Work", "/work")
	require.NoError(t, err)

	again, err := rigged.Create(context.Background(), "s1", "Other", "/work")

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
		{"blank name", [2]string{"  ", "/work"}, nil, space.ErrNameEmpty},
		{"relative root", [2]string{"Work", "work"}, nil, space.ErrRootNotAbsolute},
		{"missing root", [2]string{"Work", "/work"}, fs.ErrNotExist, space.ErrFolderNotFound},
		{"unreadable root", [2]string{"Work", "/work"}, unreadable, unreadable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			w := &world{statErr: tc.statErr}

			_, err := newRig(t, w).Create(context.Background(), "s1", tc.input[0], tc.input[1])

			require.ErrorIs(t, err, tc.want)
			assert.Zero(t, w.creates)
		})
	}
}
