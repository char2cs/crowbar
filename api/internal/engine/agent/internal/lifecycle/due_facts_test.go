package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type fakeEmitter struct {
	facts []event.Fact
	err   error
}

func (e *fakeEmitter) Emit(
	_ context.Context,
	_ any,
	fact event.Fact,
) error {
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
			err := lifecycle.NewDueFacts(emitter).MoveDue(context.Background(), "s1", payload)
			requireFailure(t, err, tc.wantErr)
			require.Len(t, emitter.facts, 1)
			fact := emitter.facts[0]
			require.Equal(t, event.ThreadMoveDue, fact.Name)
			require.Equal(t, "t1", fact.Target)
			require.Equal(t, "s1", fact.Space)
			require.JSONEq(t, `{"thread":"t1","move":"m1","prepare":"git.branch-out-cut"}`, string(fact.Payload))
		})
	}
}
