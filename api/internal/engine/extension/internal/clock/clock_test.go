package clock_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/cpu"
)

type heldSource struct {
	now   time.Time
	delay time.Duration
	fire  func()
}

func (s *heldSource) Now() time.Time {
	return s.now
}

func (s *heldSource) AfterFunc(
	delay time.Duration,
	fire func(),
) budget.Timer {
	s.delay, s.fire = delay, fire
	return nil
}

func (s *heldSource) ThreadCPU() (
	cpu.Thread,
	error,
) {
	return cpu.New()
}

func TestNew_ReadsTheTimeOfItsSource(t *testing.T) {
	source := &heldSource{now: time.Unix(7, 0)}

	require.Equal(t, source.now, clock.New(source).Now())
}
