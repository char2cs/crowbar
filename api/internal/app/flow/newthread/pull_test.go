package newthread_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
)

type pullFooters struct {
	answer newthread.PullAnswer
	err    error
	asked  []newthread.PullInput
}

func (p *pullFooters) Footer(
	_ context.Context,
	in newthread.PullInput,
) (
	newthread.PullAnswer,
	error,
) {
	p.asked = append(p.asked, in)
	return p.answer, p.err
}

type pullCase struct {
	name       string
	answer     newthread.PullAnswer
	err        error
	wantSubmit string
	wantValues string
	wantErr    error
}

func TestPullEntry(t *testing.T) {
	t.Parallel()

	where := "this worktree"
	tests := []pullCase{
		{
			name: "each field default becomes a value",
			answer: newthread.PullAnswer{Submit: submitID, Fields: []newthread.PullField{
				{ID: "where", Default: &where},
				{ID: "branch"},
			}},
			wantSubmit: submitID,
			wantValues: `{"where":"this worktree"}`,
		},
		{name: "no fields submit no values", answer: newthread.PullAnswer{Submit: submitID}, wantSubmit: submitID, wantValues: `{}`},
		{name: "an answer without a submit is refused", answer: newthread.PullAnswer{}, wantErr: newthread.ErrNoFooter},
		{name: "a failed pull is an error", err: errStore, wantErr: errStore},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c pullCase) check(t *testing.T) {
	t.Parallel()

	footers := &pullFooters{answer: c.answer, err: c.err}
	in := newthread.PullInput{Ext: gitExt, Space: spaceID, Folder: gitFolder}

	got, err := newthread.NewPull(footers).Entry(context.Background(), in)

	assert.Equal(t, []newthread.PullInput{in}, footers.asked)
	if c.wantErr != nil {
		require.ErrorIs(t, err, c.wantErr)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, gitExt, got.Ext)
	assert.Equal(t, c.wantSubmit, got.Submit)
	assert.JSONEq(t, c.wantValues, string(got.Values))
}
