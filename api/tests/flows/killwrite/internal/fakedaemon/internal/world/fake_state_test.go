package world

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFakeState_SpaceFindsByID(t *testing.T) {
	state := FakeState{Spaces: []*FakeSpace{{ID: "a"}, {ID: "b"}}}

	found, err := state.Space("b")
	require.NoError(t, err)
	require.Same(t, state.Spaces[1], found)

	_, err = state.Space("c")
	require.ErrorIs(t, err, ErrNoSpace)
}

func TestFakeState_NextNumbersIdentifiersInOrder(t *testing.T) {
	state := FakeState{}

	require.Equal(t, "x-1", state.Next("x-"))
	require.Equal(t, "y-2", state.Next("y-"))
}
