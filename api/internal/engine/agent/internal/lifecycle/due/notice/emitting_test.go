package notice_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due/notice"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"
)

type dueEmitCase struct {
	name       string
	Records    map[string]record.Record
	announceOn error
	wantErr    string
	wantSent   bool
}

func (c dueEmitCase) run(
	t *testing.T,
) {
	t.Helper()
	announcer := &notice.DueRecorder{Err: c.announceOn}
	dueValue := notice.NewEmit(&notice.FakeRecords{Records: c.Records}, announcer.MoveDue)
	err := dueValue.Emit(context.Background(), "t1", runner.Move{RequestID: "m1"}, "git.branch-out-cut")
	notice.RequireFailure(t, err, c.wantErr)
	want := notice.Payload{Thread: "t1", Move: "m1", Prepare: "git.branch-out-cut"}
	if c.wantSent {
		require.Equal(t, []string{"s1"}, announcer.Spaces)
		require.Equal(t, []notice.Payload{want}, announcer.Payloads)
		return
	}
	require.Empty(t, announcer.Payloads)
}

func TestDueEmitEmit(t *testing.T) {
	known := map[string]record.Record{"t1": {ID: "t1", SpaceID: "s1"}}
	tests := []dueEmitCase{
		{name: "the due move is announced to the thread's Space", Records: known, wantSent: true},
		{name: "an unknown thread announces nothing", wantErr: "no such thread"},
		{
			name: "an announce failure is reported", Records: known, announceOn: errors.New("outbox down"),
			wantErr: "outbox down", wantSent: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
