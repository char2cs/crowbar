package port_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal/port"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestGuardIdleReportsNothingWorking(t *testing.T) {
	for _, id := range []thread.ID{"a", "b", ""} {
		if port.GuardIdle(port.None).IsWorking(id) {
			t.Fatalf("thread %q reported working", id)
		}
	}
}
