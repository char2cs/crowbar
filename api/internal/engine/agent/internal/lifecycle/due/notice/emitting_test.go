package notice_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/duefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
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
	announcer := &duefix.DueRecorder{Err: c.announceOn}
	dueValue := due.NewEmit(&preparefix.FakeRecords{Records: c.Records}, announcer)
	err := dueValue.Emit(context.Background(), "t1", runner.Move{RequestID: "m1"}, "git.branch-out-cut")
	capabilityfix.RequireFailure(t, err, c.wantErr)
	want := due.Payload{Thread: "t1", Move: "m1", Prepare: "git.branch-out-cut"}
	if c.wantSent {
		require.Equal(t, []string{"s1"}, announcer.Spaces)
		require.Equal(t, []due.Payload{want}, announcer.Payloads)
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
