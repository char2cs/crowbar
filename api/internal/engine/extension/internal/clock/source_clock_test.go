package clock_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
)

func TestAfter_DeliversWhenTheSourceFiresItsTimer(t *testing.T) {
	source := &heldSource{now: time.Unix(7, 0)}

	fired := clock.New(source).After(time.Minute)

	require.Equal(t, time.Minute, source.delay)
	require.Empty(t, fired)
	source.fire()
	require.Equal(t, source.now, <-fired)
}
