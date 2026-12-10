package snapshot_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var _ snapshot.Lineage = port.PlacementTree(nil)

const lineageTemplate = "This thread descends from:\n{lineage}"

type fakeConversations struct {
	text     string
	err      error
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
	return f.text, f.err
}

type fakeLineage struct {
	ancestors []string
	err       error
}

func (f fakeLineage) Ancestors(
	context.Context,
	string,
) (
	[]string,
	error,
) {
	return f.ancestors, f.err
}

func TestHandoffAssembleHandoffIsAFreshConversation(t *testing.T) {
	conversations := &fakeConversations{text: "user: hi\n\n"}
	handoff := snapshot.NewHandoff(conversations, fakeLineage{}, lineageTemplate)

	got, err := handoff.AssembleHandoff(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "user: hi\n\n", got)
	assert.Equal(t, "t1", conversations.threadID)
}

func TestHandoffAssembleHandoffPassesTheFailureOn(t *testing.T) {
	boom := errors.New("ledger gone")
	handoff := snapshot.NewHandoff(&fakeConversations{err: boom}, fakeLineage{}, lineageTemplate)

	_, err := handoff.AssembleHandoff(t.Context(), "t1")

	require.ErrorIs(t, err, boom)
}

func TestHandoffThreadContextListsAncestorsNearestFirst(t *testing.T) {
	handoff := snapshot.NewHandoff(&fakeConversations{}, fakeLineage{ancestors: []string{"p1", "p2"}}, lineageTemplate)

	got, err := handoff.ThreadContext(t.Context(), "t1")

	require.NoError(t, err)
	assert.Contains(t, got, "- p1\n- p2")
	assert.NotContains(t, got, "{lineage}")
	assert.Contains(t, got, "This thread descends from")
}

func TestHandoffThreadContextIsEmptyWithoutAncestors(t *testing.T) {
	handoff := snapshot.NewHandoff(&fakeConversations{}, fakeLineage{}, lineageTemplate)

	got, err := handoff.ThreadContext(t.Context(), "t1")

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestHandoffThreadContextLineageFailureIsWrapped(t *testing.T) {
	boom := errors.New("tree gone")
	handoff := snapshot.NewHandoff(&fakeConversations{}, fakeLineage{err: boom}, lineageTemplate)

	_, err := handoff.ThreadContext(t.Context(), "t1")

	require.ErrorIs(t, err, boom)
}
