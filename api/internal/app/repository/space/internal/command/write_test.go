package command_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

var errSave = errors.New("save refused")

type refusing struct {
	memory
}

func (r *refusing) Save(
	_ context.Context,
	_ space.Space,
) error {
	return errSave
}

type refusingUnit struct {
	committed *refusing
}

func (u *refusingUnit) Atomically(
	_ context.Context,
	fn func(tx *refusing) error,
) error {
	return fn(u.committed)
}

func TestWrite_RefusedSaveFailsTheCommand(t *testing.T) {
	store := &refusing{memory: memory{rows: []space.Space{{ID: "s1", Name: "Work"}}}}
	exec := command.New[*refusing](&refusingUnit{committed: store})

	_, err := exec.Rename(context.Background(), "s1", "Home")

	require.ErrorIs(t, err, errSave)
	assert.Equal(t, "Work", store.rows[0].Name)
}
