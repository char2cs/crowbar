package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestCreate(t *testing.T) {
	t.Parallel()

	create := func(req newthread.CreateRequest) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Creation.Create(t.Context(), req)
			return err
		}
	}
	valid := newthread.CreateRequest{ID: validID, Space: "space", Surface: agent.SurfaceChat}
	runErrCases(t, []errCase{
		{name: "creates", run: create(valid), calls: []string{"create " + validID + " space"}},
		{name: "empty surface", run: create(newthread.CreateRequest{ID: validID, Space: "space"}), calls: []string{"create " + validID + " space"}},
		{name: "terminal surface", run: create(newthread.CreateRequest{ID: validID, Space: "space", Surface: agent.SurfaceTerminal}), calls: []string{"create " + validID + " space"}},
	})
}

func TestCreateReturnsTheThread(t *testing.T) {
	t.Parallel()

	fake := &fakeAgent{thread: agent.Thread{ID: validID, Title: "made"}}
	usecase := newUsecase(fake, &fakeFiles{})

	got, err := usecase.Creation.Create(t.Context(), newthread.CreateRequest{ID: validID, Space: "space"})

	require.NoError(t, err)
	assert.Equal(t, fake.thread, got)
}
