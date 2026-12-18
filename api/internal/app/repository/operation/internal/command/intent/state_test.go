package intent_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/intent"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	stateID      = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d203"
	siblingState = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d204"
)

func TestSaveState(t *testing.T) {
	t.Parallel()

	tests := []saveStateCase{
		{name: "saves valid json", state: `{"checked":true}`},
		{name: "refuses text that is not json", state: `{`, wantCode: problem.InvalidArgument},
		{name: "unknown operation", state: `{}`, missing: true, wantCode: problem.NotFound},
		{name: "refused once finished", state: `{}`, finished: true, wantCode: problem.Conflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type saveStateCase struct {
	name     string
	state    string
	missing  bool
	finished bool
	wantCode problem.Code
}

func (c saveStateCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := spy.NewOps(t)
	clock := spy.NewClock()
	spy.MustStart(t, ops, clock, spy.TestSpec(stateID))
	sibling := spy.TestSpec(siblingState)
	sibling.Subject.Folder = "folder-2"
	spy.MustStart(t, ops, clock, sibling)
	if c.finished {
		_, err := finish.Finish(context.Background(), ops, clock, stateID)
		require.NoError(t, err)
	}
	id := stateID
	if c.missing {
		id = spy.OtherID
	}

	err := intent.SaveState(context.Background(), ops, clock, id, json.RawMessage(c.state))

	assert.Equal(t, c.wantCode, spy.CodeOf(err))
	if err != nil {
		return
	}
	assert.JSONEq(t, c.state, string(spy.MustFind(t, ops, id).RetryState))
	assert.Empty(t, spy.MustFind(t, ops, siblingState).RetryState)
}
