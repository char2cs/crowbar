package model_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
)

func TestState_SpaceFindsByID(t *testing.T) {
	state := model.State{Spaces: []*model.Space{{ID: "a"}, {ID: "b"}}}

	found, err := state.Space("b")
	require.NoError(t, err)
	require.Same(t, state.Spaces[1], found)

	_, err = state.Space("c")
	require.ErrorIs(t, err, model.ErrNoSpace)
}

func TestState_NextNumbersIdentifiersInOrder(t *testing.T) {
	state := model.State{}

	require.Equal(t, "x-1", state.Next("x-"))
	require.Equal(t, "y-2", state.Next("y-"))
}
