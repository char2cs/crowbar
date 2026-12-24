package retrieval_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrieval"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainpull "github.com/char2cs/crowbar/api/internal/domain/extension/pull"
	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type pullFooters struct {
	answer domainpull.Answer
	err    error
	asked  []input.Retrieval
}

func (p *pullFooters) Footer(
	_ context.Context,
	in input.Retrieval,
) (
	domainpull.Answer,
	error,
) {
	p.asked = append(p.asked, in)
	return p.answer, p.err
}

type pullCase struct {
	name       string
	answer     domainpull.Answer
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
			answer: domainpull.Answer{Submit: submitID, Fields: []request.Field{
				{ID: "where", Default: &where},
				{ID: "branch"},
			}},
			wantSubmit: submitID,
			wantValues: `{"where":"this worktree"}`,
		},
		{name: "no fields submit no values", answer: domainpull.Answer{Submit: submitID}, wantSubmit: submitID, wantValues: `{}`},
		{name: "an answer without a submit is refused", answer: domainpull.Answer{}, wantErr: retrieval.ErrNoFooter},
		{name: "a failed pull is an error", err: errStore, wantErr: errStore},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c pullCase) check(t *testing.T) {
	t.Parallel()

	footers := &pullFooters{answer: c.answer, err: c.err}
	in := input.Retrieval{Ext: gitExt, Space: spaceID, Folder: gitFolder}

	got, err := retrieval.New(footers).Entry(context.Background(), in)

	assert.Equal(t, []input.Retrieval{in}, footers.asked)
	if c.wantErr != nil {
		require.ErrorIs(t, err, c.wantErr)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, gitExt, got.Ext)
	assert.Equal(t, c.wantSubmit, got.Submit)
	assert.JSONEq(t, c.wantValues, string(got.Values))
}

func TestErrNoFooterSpeaksToThePerson(t *testing.T) {
	t.Parallel()

	_, err := retrieval.New(&pullFooters{}).Entry(context.Background(), input.Retrieval{Ext: gitExt})

	assert.Equal(t, "This folder is not ready for a new thread yet. Retry when it is.", problem.Of(err).Message)
}

const (
	spaceID   = "space-1"
	gitFolder = "repo"
	gitExt    = extension.ID("git")
	submitID  = "git.new-thread"
)

var errStore = errors.New("store failed")
