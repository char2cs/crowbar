package containment_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func TestBackoffGrowsPerCrash(t *testing.T) {
	c, clock := newFixture()
	for _, want := range []time.Duration{ceiling.CrashBackoffFirst, ceiling.CrashBackoffSecond} {
		require.Error(t, run(c, git, trap))

		status := c.Status(git)
		require.Equal(t, containment.CrashStateBackoff, status.State)
		require.Equal(t, want, status.RetryAt.Sub(clock.Now()))
		clock.advance(want)
	}
}
