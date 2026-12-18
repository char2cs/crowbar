package due_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/sessionmove"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type fakeEmitter struct {
	facts []event.Fact
	txs   []any
	Err   error
}

func (e *fakeEmitter) Emit(
	_ context.Context,
	tx any,
	fact event.Fact,
) error {
	e.txs = append(e.txs, tx)
	e.facts = append(e.facts, fact)
	return e.Err
}

var (
	_ port.Emitter                   = (*fakeEmitter)(nil)
	_ due.Announcer                  = (*due.Facts)(nil)
	_ runner.Dirs                    = (*workdir.RunnerTmpDirs)(nil)
	_ live.RunnerExits               = (*exit.RunnerExitHandler)(nil)
	_ session.ResumeSessionAnnouncer = (*sessionmove.SessionAnnounce)(nil)
)

func TestDueFactsMoveDue(t *testing.T) {
	tests := []struct {
		name    string
		emitErr error
		wantErr string
	}{
		{name: "the move is announced as a thread fact"},
		{name: "an emit failure is reported", emitErr: errors.New("outbox down"), wantErr: "outbox down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			emitter := &fakeEmitter{Err: tc.emitErr}
			payload := due.Payload{Thread: "t1", Move: "m1", Prepare: "git.branch-out-cut"}
			err := due.NewFacts(emitter, openDB(t)).MoveDue(context.Background(), "s1", payload)
			capabilityfix.RequireFailure(t, err, tc.wantErr)
			require.Len(t, emitter.facts, 1)
			require.IsType(t, &sql.Tx{}, emitter.txs[0])
			fact := emitter.facts[0]
			require.Equal(t, event.ThreadMoveDue, fact.Name)
			require.Equal(t, "t1", fact.Target)
			require.Equal(t, "s1", fact.Space)
			require.JSONEq(t, `{"thread":"t1","move":"m1","prepare":"git.branch-out-cut"}`, string(fact.Payload))
		})
	}
}

func openDB(
	t *testing.T,
) *sql.DB {
	t.Helper()
	gormDB, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "due.db"))
	require.NoError(t, err)
	db, err := gormDB.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}
