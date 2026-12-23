package due_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/due"
)

type recordedFail struct {
	kind   operation.Kind
	label  string
	thread thread.ID
	cause  error
}

type recordedDismiss struct {
	kind   operation.Kind
	thread thread.ID
}

type fakeParkedOperations struct {
	fails      []recordedFail
	dismisses  []recordedDismiss
	dismissErr error
	failing    []thread.ID
	listErr    error
}

func (f *fakeParkedOperations) Failing(
	context.Context,
	operation.Kind,
) (
	[]thread.ID,
	error,
) {
	return f.failing, f.listErr
}

func (f *fakeParkedOperations) Fail(
	_ context.Context,
	kind operation.Kind,
	label string,
	threadID thread.ID,
	cause error,
) error {
	f.fails = append(f.fails, recordedFail{kind: kind, label: label, thread: threadID, cause: cause})
	return nil
}

func (f *fakeParkedOperations) Dismiss(
	_ context.Context,
	kind operation.Kind,
	threadID thread.ID,
) error {
	f.dismisses = append(f.dismisses, recordedDismiss{kind: kind, thread: threadID})
	return f.dismissErr
}

type parkedCase struct {
	name      string
	threadID  string
	wantFails int
}

func (c parkedCase) run(
	t *testing.T,
) {
	t.Helper()
	cause := errors.New("read model down")
	ops := &fakeParkedOperations{}

	due.NewParkedReports(ops).Parked(t.Context(), c.threadID, cause)

	require.Len(t, ops.fails, c.wantFails)
	if c.wantFails == 0 {
		return
	}
	got := ops.fails[0]
	assert.Equal(t, operation.Kind("thread.save"), got.kind)
	assert.Equal(t, "Save chat", got.label)
	assert.Equal(t, thread.ID(c.threadID), got.thread)
	var reason *problem.Error
	require.ErrorAs(t, got.cause, &reason)
	assert.Equal(t, problem.Unavailable, reason.Code)
	assert.Contains(t, reason.Error(), "Crowbar stopped saving this chat's changes until it restarts")
	assert.ErrorIs(t, got.cause, cause)
}

func TestParkedReports_Parked(t *testing.T) {
	tests := []parkedCase{
		{name: "a parked chat is a failed save on its thread", threadID: "t1", wantFails: 1},
		{name: "an empty thread id is only logged", threadID: "", wantFails: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestParkedReports_Restarted(t *testing.T) {
	tests := []struct {
		name       string
		dismissErr error
		wantErr    bool
	}{
		{name: "a restart dismisses the failed save of the thread"},
		{name: "a dismiss failure is returned", dismissErr: errors.New("db down"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ops := &fakeParkedOperations{dismissErr: tt.dismissErr}

			err := due.NewParkedReports(ops).Restarted(t.Context(), "t1")

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, []recordedDismiss{{kind: "thread.save", thread: "t1"}}, ops.dismisses)
		})
	}
}

func TestParkedReports_Failing(t *testing.T) {
	ops := &fakeParkedOperations{failing: []thread.ID{"t1", "t2"}}

	ids, err := due.NewParkedReports(ops).Failing(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []string{"t1", "t2"}, ids)

	ops.listErr = errors.New("db down")
	_, err = due.NewParkedReports(ops).Failing(t.Context())
	require.ErrorIs(t, err, ops.listErr)
}
