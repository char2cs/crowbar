package structure

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestGuardIdleReportsNothingWorking(t *testing.T) {
	for _, thread := range []thread.ID{"a", "b", ""} {
		if guardIdle(none).IsWorking(thread) {
			t.Fatalf("thread %q reported working", thread)
		}
	}
}
