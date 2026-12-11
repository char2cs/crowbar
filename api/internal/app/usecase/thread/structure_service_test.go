package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestStructure(t *testing.T) {
	t.Parallel()

	move := func(req thread.MoveRequest) func(thread.Usecase) error {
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
			_, err := usecase.Structure.Delete(t.Context(), id)
			return err
		}
	}
	runErrCases(t, []errCase{
		{
			name:  "move",
			run:   move(thread.MoveRequest{Space: "s1", ID: "t1", Parent: "f1", Index: 2}),
			calls: []string{"move t1 f1 2"},
		},
		{name: "move without space", run: move(thread.MoveRequest{ID: "t1"}), fail: thread.ErrSpaceRequired},
		{name: "move without id", run: move(thread.MoveRequest{Space: "s1"}), fail: thread.ErrThreadRequired},
		{name: "cancel move", run: cancel("t1"), calls: []string{"cancel-move t1 changed my mind"}},
		{name: "cancel move without id", run: cancel(""), fail: thread.ErrThreadRequired},
		{name: "delete", run: remove("t1"), calls: []string{"delete t1"}},
		{name: "delete without id", run: remove(""), fail: thread.ErrThreadRequired},
	})
}

func TestDeleteReturnsTheTakenThreads(t *testing.T) {
	t.Parallel()

	usecase := newUsecase(&fakeAgent{taken: []string{"t2", "t3"}}, &fakeFiles{})

	taken, err := usecase.Structure.Delete(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, []string{"t2", "t3"}, taken)
}
