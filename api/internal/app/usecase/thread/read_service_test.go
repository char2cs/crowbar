package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestReads(t *testing.T) {
	t.Parallel()

	get := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Reads.Get(t.Context(), id)
			return err
		}
	}
	list := func(space string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Reads.List(t.Context(), space)
			return err
		}
	}
	snapshot := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Reads.Snapshot(t.Context(), id)
			return err
		}
	}
	runErrCases(t, []errCase{
		{name: "get", run: get("t1"), calls: []string{"get t1"}},
		{name: "get without id", run: get(""), fail: thread.ErrThreadRequired},
		{name: "list", run: list("s1"), calls: []string{"list s1"}},
		{name: "list without space", run: list(""), fail: thread.ErrSpaceRequired},
		{name: "snapshot", run: snapshot("t1"), calls: []string{"snapshot t1"}},
		{name: "snapshot without id", run: snapshot(""), fail: thread.ErrThreadRequired},
	})
}

func TestReadsReturnTheEngineValues(t *testing.T) {
	t.Parallel()

	fake := &fakeAgent{
		thread:  agent.Thread{ID: "t1"},
		threads: []agent.Thread{{ID: "t1"}, {ID: "t2"}},
	}
	usecase := newUsecase(fake, &fakeFiles{})

	one, oneErr := usecase.Reads.Get(t.Context(), "t1")
	all, allErr := usecase.Reads.List(t.Context(), "s1")

	require.NoError(t, oneErr)
	require.NoError(t, allErr)
	assert.Equal(t, model.ThreadView{ID: "t1"}, one)
	assert.Equal(t, []model.ThreadView{{ID: "t1"}, {ID: "t2"}}, all)
}
