package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestStructure(t *testing.T) {
	t.Parallel()

	move := func(req structure.MoveThreadRequest) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Structure.Move(t.Context(), req)
		}
	}
	cancel := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Structure.CancelMove(t.Context(), id, "changed my mind")
		}
	}
	remove := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Structure.Delete(t.Context(), id)
		}
	}
	runErrCases(t, []errCase{
		{
			name:  "move",
			run:   move(structure.MoveThreadRequest{Space: "s1", ID: "t1", Parent: "f1", Index: 2}),
			calls: []string{"move t1 f1 2"},
		},
		{name: "move without space", run: move(structure.MoveThreadRequest{ID: "t1"}), fail: thread.ErrSpaceRequired},
		{name: "move without id", run: move(structure.MoveThreadRequest{Space: "s1"}), fail: thread.ErrThreadRequired},
		{name: "cancel move", run: cancel("t1"), calls: []string{"cancel-move t1 changed my mind"}},
		{name: "cancel move without id", run: cancel(""), fail: thread.ErrThreadRequired},
		{name: "delete", run: remove("t1"), calls: []string{"delete t1"}},
		{name: "delete without id", run: remove(""), fail: thread.ErrThreadRequired},
	})
}
