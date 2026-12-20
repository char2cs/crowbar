package edit_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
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
	spy.RunErrCases(t, []spy.ErrCase{
		{Name: "rename", Run: rename("t1"), Calls: []string{"rename t1 title user"}},
		{Name: "rename without id", Run: rename(""), Fail: threadargument.ErrThreadRequired},
		{Name: "permission level", Run: level("t1"), Calls: []string{"level t1 trusted"}},
		{Name: "permission level without id", Run: level(""), Fail: threadargument.ErrThreadRequired},
		{Name: "selection", Run: selection("t1"), Calls: []string{"selection t1 opus high"}},
		{Name: "selection without id", Run: selection(""), Fail: threadargument.ErrThreadRequired},
	})
}
