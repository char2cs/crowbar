package doc_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/doc"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeDocAdmitter struct{ allowed string }

func (f fakeDocAdmitter) Admit(
	_ context.Context,
	path string,
) error {
	if path != f.allowed {
		return problem.New(problem.Forbidden, "not a host document")
	}
	return nil
}

func TestSourceDoc_AdmitsTheHostDocument(t *testing.T) {
	src := doc.New(fakeDocAdmitter{allowed: "/h/notes.md"})

	err := src.Admit(t.Context(), subscription.Scope{Kind: subscription.Doc, Key: "/h/notes.md"})

	require.NoError(t, err)
}

func TestSourceDoc_RefusesAnyOtherPath(t *testing.T) {
	src := doc.New(fakeDocAdmitter{allowed: "/h/notes.md"})

	err := src.Admit(t.Context(), subscription.Scope{Kind: subscription.Doc, Key: "/h/other.md"})

	assert.Equal(t, problem.Forbidden, problem.CodeOf(err))
}

func TestSourceDoc_SnapshotsNothing(t *testing.T) {
	snap, err := doc.New(fakeDocAdmitter{}).Read(t.Context(), "/h/notes.md")

	require.NoError(t, err)
	assert.Equal(t, topic.Snapshot{}, snap)
}
