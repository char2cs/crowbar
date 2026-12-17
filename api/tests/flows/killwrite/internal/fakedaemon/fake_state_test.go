package fakedaemon

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFakeState_SpaceFindsByID(t *testing.T) {
	state := fakeState{Spaces: []*fakeSpace{{ID: "a"}, {ID: "b"}}}

	found, err := state.space("b")
	require.NoError(t, err)
	require.Same(t, state.Spaces[1], found)

	_, err = state.space("c")
	require.ErrorIs(t, err, errNoSpace)
}

func TestFakeState_NextNumbersIdentifiersInOrder(t *testing.T) {
	state := fakeState{}

	require.Equal(t, "x-1", state.next("x-"))
	require.Equal(t, "y-2", state.next("y-"))
}
