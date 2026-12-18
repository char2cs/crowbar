package lifecycle_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type dueRecorder struct {
	mu       sync.Mutex
	spaces   []string
	payloads []lifecycle.DuePayload
	err      error
}

func (r *dueRecorder) MoveDue(
	_ context.Context,
	spaceID string,
	payload lifecycle.DuePayload,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.spaces = append(r.spaces, spaceID)
	r.payloads = append(r.payloads, payload)
	return r.err
}

type dueEmitCase struct {
	name       string
	records    map[string]record.Record
	announceOn error
	wantErr    string
	wantSent   bool
}

func (c dueEmitCase) run(
	t *testing.T,
) {
	t.Helper()
	announcer := &dueRecorder{err: c.announceOn}
	due := lifecycle.NewDueEmit(&fakeRecords{records: c.records}, announcer)
	err := due.Emit(context.Background(), "t1", ledger.Move{RequestID: "m1"}, "git.branch-out-cut")
	requireFailure(t, err, c.wantErr)
	want := lifecycle.DuePayload{Thread: "t1", Move: "m1", Prepare: "git.branch-out-cut"}
	if c.wantSent {
		require.Equal(t, []string{"s1"}, announcer.spaces)
		require.Equal(t, []lifecycle.DuePayload{want}, announcer.payloads)
		return
	}
	require.Empty(t, announcer.payloads)
}

func TestDueEmitEmit(t *testing.T) {
	known := map[string]record.Record{"t1": {ID: "t1", SpaceID: "s1"}}
	tests := []dueEmitCase{
		{name: "the due move is announced to the thread's Space", records: known, wantSent: true},
		{name: "an unknown thread announces nothing", wantErr: "no such thread"},
		{
			name: "an announce failure is reported", records: known, announceOn: errors.New("outbox down"),
			wantErr: "outbox down", wantSent: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
