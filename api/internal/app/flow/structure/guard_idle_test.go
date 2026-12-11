package structure

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestGuardIdleReportsNothingWorking(t *testing.T) {
	for _, thread := range []domain.ThreadID{"a", "b", ""} {
		if guardIdle(none).IsWorking(thread) {
			t.Fatalf("thread %q reported working", thread)
		}
	}
}
