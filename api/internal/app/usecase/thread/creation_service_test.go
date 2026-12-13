package thread_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestCreate(t *testing.T) {
	t.Parallel()

	create := func(req thread.CreateRequest) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Creation.Create(t.Context(), req)
			return err
		}
	}
	valid := thread.CreateRequest{ID: validID, Space: "space", Surface: agent.SurfaceChat}
	runErrCases(t, []errCase{
		{name: "creates", run: create(valid), calls: []string{"create " + validID + " space"}},
		{name: "empty surface", run: create(thread.CreateRequest{ID: validID, Space: "space"}), calls: []string{"create " + validID + " space"}},
		{name: "terminal surface", run: create(thread.CreateRequest{ID: validID, Space: "space", Surface: agent.SurfaceTerminal}), calls: []string{"create " + validID + " space"}},
	})
}

func TestCreateSubmitsOnlyAPendingThread(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		state     string
		wantCalls []string
		wantErr   error
	}{
		{name: "a pending thread is submitted", state: "pending", wantCalls: []string{"create " + validID + " space", "submit " + validID + " space"}},
		{name: "a started thread is not", state: "running", wantCalls: []string{"create " + validID + " space"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeAgent{thread: agent.Thread{ID: validID, State: tt.state}}

			_, err := newUsecase(fake, &fakeFiles{}).Creation.Create(t.Context(), thread.CreateRequest{ID: validID, Space: "space"})

			require.NoError(t, err)
			assert.Equal(t, tt.wantCalls, fake.calls)
		})
	}
}

func TestCreateReportsAFailedSubmit(t *testing.T) {
	t.Parallel()

	fake := &submitFailing{fakeAgent: fakeAgent{thread: agent.Thread{ID: validID, State: "pending"}}}
	usecase := thread.New(thread.Ports{Creator: fake, Submitter: fake})

	_, err := usecase.Creation.Create(t.Context(), thread.CreateRequest{ID: validID, Space: "space"})

	require.ErrorIs(t, err, errEngine)
}

type submitFailing struct {
	fakeAgent
}

func (f *submitFailing) Submit(
	_ context.Context,
	_ newthread.CreateRequest,
) error {
	return errEngine
}

func TestCreateReturnsTheThread(t *testing.T) {
	t.Parallel()

	fake := &fakeAgent{thread: agent.Thread{ID: validID, Title: "made"}}
	usecase := newUsecase(fake, &fakeFiles{})

	got, err := usecase.Creation.Create(t.Context(), thread.CreateRequest{ID: validID, Space: "space"})

	require.NoError(t, err)
	assert.Equal(t, model.ThreadView{ID: validID, Title: "made"}, got)
}
