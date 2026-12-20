package creation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/creation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestCreate(t *testing.T) {
	t.Parallel()

	create := func(req creation.CreateRequest) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Creation.Create(t.Context(), req)
			return err
		}
	}
	valid := creation.CreateRequest{ID: spy.ValidID, Space: "space", Surface: agent.SurfaceChat}
	spy.RunErrCases(t, []spy.ErrCase{
		{Name: "creates", Run: create(valid), Calls: []string{"create " + spy.ValidID + " space"}},
		{Name: "empty surface", Run: create(creation.CreateRequest{ID: spy.ValidID, Space: "space"}), Calls: []string{"create " + spy.ValidID + " space"}},
		{Name: "terminal surface", Run: create(creation.CreateRequest{ID: spy.ValidID, Space: "space", Surface: agent.SurfaceTerminal}), Calls: []string{"create " + spy.ValidID + " space"}},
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
		{name: "a pending thread is submitted", state: "pending", wantCalls: []string{"create " + spy.ValidID + " space", "submit " + spy.ValidID + " space"}},
		{name: "a started thread is not", state: "running", wantCalls: []string{"create " + spy.ValidID + " space"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fake := &spy.Agent{Record: agent.Thread{ID: spy.ValidID, State: tt.state}}

			_, err := spy.NewUsecase(fake, &spy.Files{}).Creation.Create(t.Context(), creation.CreateRequest{ID: spy.ValidID, Space: "space"})

			require.NoError(t, err)
			assert.Equal(t, tt.wantCalls, fake.Calls)
		})
	}
}

func TestCreateReportsAFailedSubmit(t *testing.T) {
	t.Parallel()

	fake := &submitFailing{Agent: spy.Agent{Record: agent.Thread{ID: spy.ValidID, State: "pending"}}}
	usecase := thread.New(thread.Ports{Creator: fake, Submitter: fake})

	_, err := usecase.Creation.Create(t.Context(), creation.CreateRequest{ID: spy.ValidID, Space: "space"})

	require.ErrorIs(t, err, spy.ErrEngine)
}

type submitFailing struct {
	spy.Agent
}

func (f *submitFailing) Submit(
	_ context.Context,
	_ newthread.CreateRequest,
) error {
	return spy.ErrEngine
}

func TestCreateReturnsTheThread(t *testing.T) {
	t.Parallel()

	fake := &spy.Agent{Record: agent.Thread{ID: spy.ValidID, Title: "made"}}
	usecase := spy.NewUsecase(fake, &spy.Files{})

	got, err := usecase.Creation.Create(t.Context(), creation.CreateRequest{ID: spy.ValidID, Space: "space"})

	require.NoError(t, err)
	assert.Equal(t, model.ThreadView{ID: spy.ValidID, Title: "made"}, got)
}

func TestCreateRejectsInvalidRequests(t *testing.T) {
	t.Parallel()

	create := func(req creation.CreateRequest) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Creation.Create(t.Context(), req)
			return err
		}
	}
	spy.RunErrCases(t, []spy.ErrCase{
		{Name: "no space", Run: create(creation.CreateRequest{ID: spy.ValidID}), Fail: threadargument.ErrSpaceRequired},
		{Name: "id not a uuid", Run: create(creation.CreateRequest{ID: "x", Space: "s"}), Fail: threadargument.ErrIDInvalid},
		{Name: "empty id", Run: create(creation.CreateRequest{Space: "s"}), Fail: threadargument.ErrIDInvalid},
		{
			Name: "unknown surface",
			Run:  create(creation.CreateRequest{ID: spy.ValidID, Space: "s", Surface: "tty"}),
			Fail: threadargument.ErrUnknownSurface,
		},
	})
}
