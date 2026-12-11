package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestSurface(t *testing.T) {
	t.Parallel()

	runErrCases(t, []errCase{
		{
			name:  "to terminal",
			run:   func(u thread.Usecase) error { return u.Surface.SwitchToTerminal(t.Context(), "t1") },
			calls: []string{"surface t1 terminal"},
		},
		{
			name:  "to native",
			run:   func(u thread.Usecase) error { return u.Surface.SwitchToNative(t.Context(), "t1") },
			calls: []string{"surface t1 chat"},
		},
		{
			name: "terminal without id",
			run:  func(u thread.Usecase) error { return u.Surface.SwitchToTerminal(t.Context(), "") },
			fail: thread.ErrThreadRequired,
		},
		{
			name: "native without id",
			run:  func(u thread.Usecase) error { return u.Surface.SwitchToNative(t.Context(), "") },
			fail: thread.ErrThreadRequired,
		},
	})
}
