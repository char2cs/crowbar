package handoff_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

var _ handoff.Lineage = placement.Tree(nil)

const lineageTemplate = "This thread descends from:\n{lineage}"

type fakeConversations struct {
	text     string
	Err      error
	threadID string
}

func (f *fakeConversations) AssembleFresh(
	_ context.Context,
	threadID string,
) (
	string,
	error,
) {
	f.threadID = threadID
	return f.text, f.Err
}

type fakeLineage struct {
	ancestors []string
	Err       error
}

func (f fakeLineage) Ancestors(
	context.Context,
	string,
) (
	[]string,
	error,
) {
	return f.ancestors, f.Err
}

func TestHandoffAssembleHandoffIsAFreshConversation(t *testing.T) {
	conversations := &fakeConversations{text: "user: hi\n\n"}
	subject := handoff.NewHandoff(conversations, fakeLineage{}, lineageTemplate)

	got, err := subject.AssembleHandoff(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "user: hi\n\n", got)
	assert.Equal(t, "t1", conversations.threadID)
}

func TestHandoffAssembleHandoffPassesTheFailureOn(t *testing.T) {
	boom := errors.New("ledger gone")
	subject := handoff.NewHandoff(&fakeConversations{Err: boom}, fakeLineage{}, lineageTemplate)

	_, err := subject.AssembleHandoff(t.Context(), "t1")

	require.ErrorIs(t, err, boom)
}

func TestHandoffThreadContextListsAncestorsNearestFirst(t *testing.T) {
	subject := handoff.NewHandoff(&fakeConversations{}, fakeLineage{ancestors: []string{"p1", "p2"}}, lineageTemplate)

	got, err := subject.ThreadContext(t.Context(), "t1")

	require.NoError(t, err)
	assert.Contains(t, got, "- p1\n- p2")
	assert.NotContains(t, got, "{lineage}")
	assert.Contains(t, got, "This thread descends from")
}

func TestHandoffThreadContextIsEmptyWithoutAncestors(t *testing.T) {
	subject := handoff.NewHandoff(&fakeConversations{}, fakeLineage{}, lineageTemplate)

	got, err := subject.ThreadContext(t.Context(), "t1")

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestHandoffThreadContextLineageFailureIsWrapped(t *testing.T) {
	boom := errors.New("tree gone")
	subject := handoff.NewHandoff(&fakeConversations{}, fakeLineage{Err: boom}, lineageTemplate)

	_, err := subject.ThreadContext(t.Context(), "t1")

	require.ErrorIs(t, err, boom)
}

const (
	freshWrapper  = "FRESH[{conversation}]"
	resumeWrapper = "RESUME[{conversation}]"
	AssembleChat  = "t1"
)
