package lifecycle_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type fakeEmitter struct {
	facts []event.Fact
	txs   []any
	err   error
}

func (e *fakeEmitter) Emit(
	_ context.Context,
	tx any,
	fact event.Fact,
) error {
	e.txs = append(e.txs, tx)
	e.facts = append(e.facts, fact)
	return e.err
}

var (
	_ port.Emitter                     = (*fakeEmitter)(nil)
	_ lifecycle.DueAnnouncer           = (*lifecycle.DueFacts)(nil)
	_ lifecycle.RunnerDirs             = (*lifecycle.RunnerTmpDirs)(nil)
	_ lifecycle.RunnerExits            = (*lifecycle.RunnerExitHandler)(nil)
	_ lifecycle.ResumeSessionAnnouncer = (*lifecycle.SessionAnnounce)(nil)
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
			emitter := &fakeEmitter{err: tc.emitErr}
			payload := lifecycle.DuePayload{Thread: "t1", Move: "m1", Prepare: "git.branch-out-cut"}
			err := lifecycle.NewDueFacts(emitter, openDB(t)).MoveDue(context.Background(), "s1", payload)
			requireFailure(t, err, tc.wantErr)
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
