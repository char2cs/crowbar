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
	readStateID  = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d205"
	readSibling  = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d206"
	readSavedRaw = `{"checked":true}`
)

func TestReadState(t *testing.T) {
	t.Parallel()

	tests := []readStateCase{
		{name: "returns the state this operation saved", id: readStateID, want: readSavedRaw},
		{name: "never returns another operation's state", id: readSibling},
		{name: "unknown operation", id: otherID, wantCode: problem.NotFound},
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

	ops, _ := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(readStateID))
	sibling := testSpec(readSibling)
	sibling.Subject.Folder = "folder-2"
	mustStart(t, ops, clock, sibling)
	require.NoError(t, SaveState(context.Background(), ops, clock, readStateID, json.RawMessage(readSavedRaw)))

	got, err := ReadState(context.Background(), ops, c.id)

	assert.Equal(t, c.wantCode, codeOf(err))
	assert.Equal(t, c.want, string(got))
}
