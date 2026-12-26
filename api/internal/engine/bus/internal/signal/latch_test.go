package signal

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLatchReleasesEveryoneWhoWaitedOnTheSameHold(t *testing.T) {
	var held latch
	held.hold()
	first := held.released
	held.hold()
	require.Equal(t, first, held.released)

	held.release()

	<-first
	assert.Nil(t, held.released)
	assert.NotPanics(t, held.release)
}
