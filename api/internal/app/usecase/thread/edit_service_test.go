package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestEdits(t *testing.T) {
	t.Parallel()

	rename := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Edits.Rename(t.Context(), id, "title", "user")
		}
	}
	level := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Edits.SetPermissionLevel(t.Context(), id, "trusted")
		}
	}
	selection := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Edits.SetSelection(t.Context(), id, "opus", "high")
		}
	}
	runErrCases(t, []errCase{
		{name: "rename", run: rename("t1"), calls: []string{"rename t1 title user"}},
		{name: "rename without id", run: rename(""), fail: thread.ErrThreadRequired},
		{name: "permission level", run: level("t1"), calls: []string{"level t1 trusted"}},
		{name: "permission level without id", run: level(""), fail: thread.ErrThreadRequired},
		{name: "selection", run: selection("t1"), calls: []string{"selection t1 opus high"}},
		{name: "selection without id", run: selection(""), fail: thread.ErrThreadRequired},
	})
}
