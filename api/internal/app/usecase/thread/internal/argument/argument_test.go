package argument_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/argument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
)

func TestEveryRouteNeedsAThread(t *testing.T) {
	t.Parallel()

	spy.RunErrCases(t, []spy.ErrCase{
		{
			Name: "retract",
			Run: func(u thread.Usecase) error {
				_, err := u.Prompts.Retract(t.Context(), "", "r1")
				return err
			},
			Fail: argument.ErrThreadRequired,
		},
		{
			Name: "snapshot",
			Run: func(u thread.Usecase) error {
				_, err := u.Reads.Snapshot(t.Context(), "")
				return err
			},
			Fail: argument.ErrThreadRequired,
		},
		{
			Name: "rename",
			Run:  func(u thread.Usecase) error { return u.Edits.Rename(t.Context(), "", "title", "user") },
			Fail: argument.ErrThreadRequired,
		},
		{
			Name: "delete",
			Run: func(u thread.Usecase) error {
				_, err := u.Structure.Delete(t.Context(), "")
				return err
			},
			Fail: argument.ErrThreadRequired,
		},
		{
			Name: "cancel move",
			Run:  func(u thread.Usecase) error { return u.Structure.CancelMove(t.Context(), "", "reason") },
			Fail: argument.ErrThreadRequired,
		},
		{
			Name: "handoff",
			Run: func(u thread.Usecase) error {
				_, err := u.Artifacts.Handoff(t.Context(), "")
				return err
			},
			Fail: argument.ErrThreadRequired,
		},
	})
}
