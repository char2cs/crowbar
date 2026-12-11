package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestHalts(t *testing.T) {
	t.Parallel()

	runErrCases(t, []errCase{
		{
			name:  "stop",
			run:   func(u thread.Usecase) error { return u.Halts.Stop(t.Context(), "t1") },
			calls: []string{"stop t1"},
		},
		{
			name: "stop without thread",
			run:  func(u thread.Usecase) error { return u.Halts.Stop(t.Context(), "") },
			fail: thread.ErrThreadRequired,
		},
		{
			name:  "kill",
			run:   func(u thread.Usecase) error { return u.Halts.Kill(t.Context(), "t1") },
			calls: []string{"kill t1"},
		},
		{
			name: "kill without thread",
			run:  func(u thread.Usecase) error { return u.Halts.Kill(t.Context(), "") },
			fail: thread.ErrThreadRequired,
		},
		{
			name:  "stop shell",
			run:   func(u thread.Usecase) error { return u.Halts.StopShell(t.Context(), "t1", "sh1") },
			calls: []string{"stop-shell t1 sh1"},
		},
		{
			name: "stop shell without thread",
			run:  func(u thread.Usecase) error { return u.Halts.StopShell(t.Context(), "", "sh1") },
			fail: thread.ErrThreadRequired,
		},
		{
			name: "stop shell without shell",
			run:  func(u thread.Usecase) error { return u.Halts.StopShell(t.Context(), "t1", "") },
			fail: thread.ErrShellRequired,
		},
	})
}
