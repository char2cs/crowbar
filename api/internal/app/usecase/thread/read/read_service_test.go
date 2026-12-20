package read_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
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
	spy.RunErrCases(t, []spy.ErrCase{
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

	fake := &spy.Agent{
		Record:  agent.Thread{ID: "t1"},
		Records: []agent.Thread{{ID: "t1"}, {ID: "t2"}},
	}
	usecase := spy.NewUsecase(fake, &spy.Files{})

	one, oneErr := usecase.Reads.Get(t.Context(), "t1")
	all, allErr := usecase.Reads.List(t.Context(), "s1")

	require.NoError(t, oneErr)
	require.NoError(t, allErr)
	assert.Equal(t, model.ThreadView{ID: "t1"}, one)
	assert.Equal(t, []model.ThreadView{{ID: "t1"}, {ID: "t2"}}, all)
}
