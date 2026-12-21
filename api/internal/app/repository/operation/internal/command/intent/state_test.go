package intent_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/intent"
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

	ops, _ := NewOps(t)
	clock := NewClock()
	MustStart(t, ops, clock, SpecOf(stateID))
	sibling := SpecOf(siblingState)
	sibling.Subject.Folder = "folder-2"
	MustStart(t, ops, clock, sibling)
	if c.finished {
		_, err := finish.Finish(context.Background(), ops, clock, stateID)
		require.NoError(t, err)
	}
	id := stateID
	if c.missing {
		id = OtherID
	}

	err := intent.SaveState(context.Background(), ops, clock, id, json.RawMessage(c.state))

	assert.Equal(t, c.wantCode, CodeOf(err))
	if err != nil {
		return
	}
	assert.JSONEq(t, c.state, string(MustFind(t, ops, id).RetryState))
	assert.Empty(t, MustFind(t, ops, siblingState).RetryState)
}

const (
	readStateID  = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d205"
	readSibling  = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d206"
	readSavedRaw = `{"checked":true}`
)

func TestReadState(t *testing.T) {
	t.Parallel()

	tests := []readStateCase{
		{name: "returns the state this operation saved", id: readStateID, want: readSavedRaw},
		{name: "never returns another operation's state", id: readSibling},
		{name: "unknown operation", id: OtherID, wantCode: problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type readStateCase struct {
	name     string
	id       string
	want     string
	wantCode problem.Code
}

func (c readStateCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := NewOps(t)
	clock := NewClock()
	MustStart(t, ops, clock, SpecOf(readStateID))
	sibling := SpecOf(readSibling)
	sibling.Subject.Folder = "folder-2"
	MustStart(t, ops, clock, sibling)
	require.NoError(t, intent.SaveState(context.Background(), ops, clock, readStateID, json.RawMessage(readSavedRaw)))

	got, err := intent.ReadState(context.Background(), ops, c.id)

	assert.Equal(t, c.wantCode, CodeOf(err))
	assert.Equal(t, c.want, string(got))
}
