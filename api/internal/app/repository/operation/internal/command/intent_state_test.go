package command

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

	ops, _ := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(stateID))
	sibling := testSpec(siblingState)
	sibling.Subject.Folder = "folder-2"
	mustStart(t, ops, clock, sibling)
	if c.finished {
		_, err := Finish(context.Background(), ops, clock, stateID)
		require.NoError(t, err)
	}
	id := stateID
	if c.missing {
		id = otherID
	}

	err := SaveState(context.Background(), ops, clock, id, json.RawMessage(c.state))

	assert.Equal(t, c.wantCode, codeOf(err))
	if err != nil {
		return
	}
	assert.JSONEq(t, c.state, string(mustFind(t, ops, id).RetryState))
	assert.Empty(t, mustFind(t, ops, siblingState).RetryState)
}
