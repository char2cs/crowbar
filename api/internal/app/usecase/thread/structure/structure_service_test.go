package structure_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	flowstructure "github.com/char2cs/crowbar/api/internal/app/flow/structure"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/structure"
)

func TestStructure(t *testing.T) {
	t.Parallel()

	move := func(req structure.MoveRequest) func(structure.Structure) error {
		return func(usecase structure.Structure) error {
			return usecase.Move(t.Context(), req)
		}
	}
	cancel := func(id string) func(structure.Structure) error {
		return func(usecase structure.Structure) error {
			return usecase.CancelMove(t.Context(), id, "changed my mind")
		}
	}
	remove := func(id string) func(structure.Structure) error {
		return func(usecase structure.Structure) error {
			_, err := usecase.Delete(t.Context(), structure.DeleteRequest{Space: "s1", ID: id, Operation: "op"})
			return err
		}
	}
	runErrCases(t, []errCase{
		{
			Name:  "move",
			Run:   move(structure.MoveRequest{Space: "s1", ID: "t1", Parent: "f1", Index: 2}),
			Calls: []string{"move t1 f1 2"},
		},
		{Name: "move without space", Run: move(structure.MoveRequest{ID: "t1"}), Fail: threadargument.ErrSpaceRequired},
		{Name: "move without id", Run: move(structure.MoveRequest{Space: "s1"}), Fail: threadargument.ErrThreadRequired},
		{Name: "cancel move", Run: cancel("t1"), Calls: []string{"cancel-move t1 changed my mind"}},
		{Name: "cancel move without id", Run: cancel(""), Fail: threadargument.ErrThreadRequired},
		{Name: "delete", Run: remove("t1"), Calls: []string{"delete s1/t1 op"}},
		{Name: "delete without id", Run: remove(""), Fail: threadargument.ErrThreadRequired},
	})
}

func TestDeleteReturnsTheTakenThreads(t *testing.T) {
	t.Parallel()

	usecase := newService(&fakeEngine{Taken: []string{"t2", "t3"}})

	taken, err := usecase.Delete(t.Context(), structure.DeleteRequest{ID: "t1"})

	require.NoError(t, err)
	assert.Equal(t, []string{"t2", "t3"}, taken)
}

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	Err   error
	Calls []string
	Taken []string
}

func (f *fakeEngine) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *fakeEngine) MoveThread(
	_ context.Context,
	req flowstructure.MoveThreadRequest,
) error {
	return f.record("move %s %s %d", req.ID, req.Parent, req.Index)
}

func (f *fakeEngine) Thread(
	_ context.Context,
	req flowstructure.DeleteRequest,
) (
	[]string,
	error,
) {
	return f.Taken, f.record("delete %s/%s %s", req.Space, req.ID, req.Operation)
}

func (f *fakeEngine) CancelMove(
	_ context.Context,
	id string,
	reason string,
) error {
	return f.record("cancel-move %s %s", id, reason)
}

func newService(
	fake *fakeEngine,
) structure.Structure {
	return structure.New(fake, fake, fake)
}

type errCase struct {
	Name  string
	Run   func(structure.Structure) error
	Fail  error
	Calls []string
}

func runErrCases(
	t *testing.T,
	cases []errCase,
) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			checkCase(t, tc)
		})
	}
}

func checkCase(
	t *testing.T,
	tc errCase,
) {
	t.Helper()
	fake := &fakeEngine{}
	err := tc.Run(newService(fake))
	if tc.Fail != nil {
		require.ErrorIs(t, err, tc.Fail)
		assert.Empty(t, fake.Calls)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tc.Calls, fake.Calls)

	failing := &fakeEngine{Err: errEngine}
	require.ErrorIs(t, tc.Run(newService(failing)), errEngine)
}
