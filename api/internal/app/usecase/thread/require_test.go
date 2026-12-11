package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestEveryRouteNeedsAThread(t *testing.T) {
	t.Parallel()

	runErrCases(t, []errCase{
		{
			name: "retract",
			run: func(u thread.Usecase) error {
				_, err := u.Prompts.Retract(t.Context(), "", "r1")
				return err
			},
			fail: thread.ErrThreadRequired,
		},
		{
			name: "snapshot",
			run: func(u thread.Usecase) error {
				_, err := u.Reads.Snapshot(t.Context(), "")
				return err
			},
			fail: thread.ErrThreadRequired,
		},
		{
			name: "rename",
			run:  func(u thread.Usecase) error { return u.Edits.Rename(t.Context(), "", "title", "user") },
			fail: thread.ErrThreadRequired,
		},
		{
			name: "delete",
			run: func(u thread.Usecase) error {
				_, err := u.Structure.Delete(t.Context(), "")
				return err
			},
			fail: thread.ErrThreadRequired,
		},
		{
			name: "cancel move",
			run:  func(u thread.Usecase) error { return u.Structure.CancelMove(t.Context(), "", "reason") },
			fail: thread.ErrThreadRequired,
		},
		{
			name: "handoff",
			run: func(u thread.Usecase) error {
				_, err := u.Artifacts.Handoff(t.Context(), "")
				return err
			},
			fail: thread.ErrThreadRequired,
		},
	})
}
