package creation_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/creation"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestCreate(t *testing.T) {
	t.Parallel()

	create := func(req creation.CreateRequest) func(creation.Creation) error {
		return func(usecase creation.Creation) error {
			_, err := usecase.Create(t.Context(), req)
			return err
		}
	}
	valid := creation.CreateRequest{ID: validID, Space: "space", Surface: agent.SurfaceChat}
	runErrCases(t, []errCase{
		{Name: "creates", Run: create(valid), Calls: []string{"create " + validID + " space"}},
		{Name: "empty surface", Run: create(creation.CreateRequest{ID: validID, Space: "space"}), Calls: []string{"create " + validID + " space"}},
		{Name: "terminal surface", Run: create(creation.CreateRequest{ID: validID, Space: "space", Surface: agent.SurfaceTerminal}), Calls: []string{"create " + validID + " space"}},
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

			fake := &fakeEngine{Record: agent.Thread{ID: validID, State: tt.state}}

			_, err := newService(fake).Create(t.Context(), creation.CreateRequest{ID: validID, Space: "space"})

			require.NoError(t, err)
			assert.Equal(t, tt.wantCalls, fake.Calls)
		})
	}
}

func TestCreateReportsAFailedSubmit(t *testing.T) {
	t.Parallel()

	fake := &submitFailing{fakeEngine: fakeEngine{Record: agent.Thread{ID: validID, State: "pending"}}}
	usecase := creation.New(fake, fake)

	_, err := usecase.Create(t.Context(), creation.CreateRequest{ID: validID, Space: "space"})

	require.ErrorIs(t, err, errEngine)
}

type submitFailing struct {
	fakeEngine
}

func (f *submitFailing) Submit(
	_ context.Context,
	_ newthread.CreateRequest,
) error {
	return errEngine
}

func TestCreateReturnsTheThread(t *testing.T) {
	t.Parallel()

	fake := &fakeEngine{Record: agent.Thread{ID: validID, Title: "made"}}
	usecase := newService(fake)

	got, err := usecase.Create(t.Context(), creation.CreateRequest{ID: validID, Space: "space"})

	require.NoError(t, err)
	assert.Equal(t, threadview.View{ID: validID, Title: "made"}, got)
}

func TestCreateRejectsInvalidRequests(t *testing.T) {
	t.Parallel()

	create := func(req creation.CreateRequest) func(creation.Creation) error {
		return func(usecase creation.Creation) error {
			_, err := usecase.Create(t.Context(), req)
			return err
		}
	}
	runErrCases(t, []errCase{
		{Name: "no space", Run: create(creation.CreateRequest{ID: validID}), Fail: threadargument.ErrSpaceRequired},
		{Name: "id not a uuid", Run: create(creation.CreateRequest{ID: "x", Space: "s"}), Fail: threadargument.ErrIDInvalid},
		{Name: "message id not a uuid", Run: create(creation.CreateRequest{ID: validID, Space: "s", PromptID: "x"}), Fail: threadargument.ErrPromptIDInvalid},
		{Name: "empty id", Run: create(creation.CreateRequest{Space: "s"}), Fail: threadargument.ErrIDInvalid},
		{
			Name: "unknown surface",
			Run:  create(creation.CreateRequest{ID: validID, Space: "s", Surface: "tty"}),
			Fail: threadargument.ErrUnknownSurface,
		},
	})
}

var errEngine = errors.New("engine failed")

const validID = "0b8f4f4e-62a1-4d57-9a53-3a0b1f2c4d5e"

type fakeEngine struct {
	Err    error
	Calls  []string
	Record agent.Thread
}

func (f *fakeEngine) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *fakeEngine) Create(
	_ context.Context,
	req newthread.CreateRequest,
) (
	agent.Thread,
	error,
) {
	return f.Record, f.record("create %s %s", req.ID, req.Space)
}

func (f *fakeEngine) Submit(
	_ context.Context,
	req newthread.CreateRequest,
) error {
	return f.record("submit %s %s", req.ID, req.Space)
}

func newService(
	fake *fakeEngine,
) creation.Creation {
	return creation.New(fake, fake)
}

type errCase struct {
	Name  string
	Run   func(creation.Creation) error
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
