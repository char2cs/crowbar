package read_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestReads(t *testing.T) {
	t.Parallel()

	get := func(id string) func(read.Read) error {
		return func(usecase read.Read) error {
			_, err := usecase.Get(t.Context(), id)
			return err
		}
	}
	list := func(space string) func(read.Read) error {
		return func(usecase read.Read) error {
			_, err := usecase.List(t.Context(), space)
			return err
		}
	}
	snapshot := func(id string) func(read.Read) error {
		return func(usecase read.Read) error {
			_, err := usecase.Snapshot(t.Context(), id)
			return err
		}
	}
	runErrCases(t, []errCase{
		{Name: "get", Run: get("t1"), Calls: []string{"get t1"}},
		{Name: "get without id", Run: get(""), Fail: threadargument.ErrThreadRequired},
		{Name: "list", Run: list("s1"), Calls: []string{"list s1"}},
		{Name: "list without space", Run: list(""), Fail: threadargument.ErrSpaceRequired},
		{Name: "snapshot", Run: snapshot("t1"), Calls: []string{"snapshot t1"}},
		{Name: "snapshot without id", Run: snapshot(""), Fail: threadargument.ErrThreadRequired},
	})
}

func TestReadsReturnTheEngineValues(t *testing.T) {
	t.Parallel()

	fake := &fakeEngine{
		Record:  agent.Thread{ID: "t1"},
		Records: []agent.Thread{{ID: "t1"}, {ID: "t2"}},
	}
	usecase := newService(fake)

	one, oneErr := usecase.Get(t.Context(), "t1")
	all, allErr := usecase.List(t.Context(), "s1")

	require.NoError(t, oneErr)
	require.NoError(t, allErr)
	assert.Equal(t, threadview.View{ID: "t1"}, one)
	assert.Equal(t, []threadview.View{{ID: "t1"}, {ID: "t2"}}, all)
}

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	Err     error
	Calls   []string
	Record  agent.Thread
	Records []agent.Thread
	Held    agent.ThreadSnapshot
}

func (f *fakeEngine) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *fakeEngine) Get(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	return f.Record, f.record("get %s", id)
}

func (f *fakeEngine) List(
	_ context.Context,
	spaceID string,
) (
	[]agent.Thread,
	error,
) {
	return f.Records, f.record("list %s", spaceID)
}

func (f *fakeEngine) Snapshot(
	_ context.Context,
	threadID string,
) (
	agent.ThreadSnapshot,
	error,
) {
	return f.Held, f.record("snapshot %s", threadID)
}

func newService(
	fake *fakeEngine,
) read.Read {
	return read.New(fake, fake)
}

type errCase struct {
	Name  string
	Run   func(read.Read) error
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
