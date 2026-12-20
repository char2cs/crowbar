package halt_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/halt"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
)

func TestHalts(t *testing.T) {
	t.Parallel()

	spy.RunErrCases(t, []spy.ErrCase{
		{
			Name:  "stop",
			Run:   func(u thread.Usecase) error { return u.Halts.Stop(t.Context(), "t1") },
			Calls: []string{"stop t1"},
		},
		{
			Name: "stop without thread",
			Run:  func(u thread.Usecase) error { return u.Halts.Stop(t.Context(), "") },
			Fail: threadargument.ErrThreadRequired,
		},
		{
			Name:  "kill",
			Run:   func(u thread.Usecase) error { return u.Halts.Kill(t.Context(), "t1") },
			Calls: []string{"kill t1"},
		},
		{
			Name: "kill without thread",
			Run:  func(u thread.Usecase) error { return u.Halts.Kill(t.Context(), "") },
			Fail: threadargument.ErrThreadRequired,
		},
		{
			Name:  "stop shell",
			Run:   func(u thread.Usecase) error { return u.Halts.StopShell(t.Context(), "t1", "sh1") },
			Calls: []string{"stop-shell t1 sh1"},
		},
		{
			Name: "stop shell without thread",
			Run:  func(u thread.Usecase) error { return u.Halts.StopShell(t.Context(), "", "sh1") },
			Fail: threadargument.ErrThreadRequired,
		},
		{
			Name: "stop shell without shell",
			Run:  func(u thread.Usecase) error { return u.Halts.StopShell(t.Context(), "t1", "") },
			Fail: halt.ErrShellRequired,
		},
	})
}
