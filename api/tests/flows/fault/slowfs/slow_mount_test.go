package slowfs_test

import (
	"sync/atomic"
	"testing"
)

func TestSlowMountUnmountsCleanly(t *testing.T) {
	var paused atomic.Int64

	mountSlow(t, t.TempDir(), &paused)
}
