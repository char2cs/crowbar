package structure_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/structure"
)

func TestStructure(t *testing.T) {
	t.Parallel()

	move := func(req structure.MoveRequest) func(thread.Usecase) error {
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
	spy.RunErrCases(t, []spy.ErrCase{
		{
			Name:  "move",
			Run:   move(structure.MoveRequest{Space: "s1", ID: "t1", Parent: "f1", Index: 2}),
			Calls: []string{"move t1 f1 2"},
		},
		{Name: "move without space", Run: move(structure.MoveRequest{ID: "t1"}), Fail: threadargument.ErrSpaceRequired},
		{Name: "move without id", Run: move(structure.MoveRequest{Space: "s1"}), Fail: threadargument.ErrThreadRequired},
		{Name: "cancel move", Run: cancel("t1"), Calls: []string{"cancel-move t1 changed my mind"}},
		{Name: "cancel move without id", Run: cancel(""), Fail: threadargument.ErrThreadRequired},
		{Name: "delete", Run: remove("t1"), Calls: []string{"delete t1"}},
		{Name: "delete without id", Run: remove(""), Fail: threadargument.ErrThreadRequired},
	})
}

func TestDeleteReturnsTheTakenThreads(t *testing.T) {
	t.Parallel()

	usecase := spy.NewUsecase(&spy.Agent{Taken: []string{"t2", "t3"}}, &spy.Files{})

	taken, err := usecase.Structure.Delete(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, []string{"t2", "t3"}, taken)
}
