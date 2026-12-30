package file_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/file"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeLocator map[string]file.Location

func (f fakeLocator) Locate(
	_ context.Context,
	id string,
) (
	at file.Location,
	err error,
) {
	at, found := f[id]
	if !found {
		return file.Location{}, problem.New(problem.NotFound, "nothing there")
	}
	return at, nil
}

func held() fakeLocator {
	return fakeLocator{"thread-1": {Thread: true, Root: "/w/a"}, "space-1": {Root: "/w"}, "row-1": {Row: true, Root: "/w/row"}}
}

func TestSourceFiles_AdmitsAThreadOrASpaceKey(t *testing.T) {
	src := file.New(held())
	for _, key := range []string{"thread-1", "space-1"} {
		t.Run(key, func(t *testing.T) {
			err := src.Admit(t.Context(), subscription.Scope{Kind: subscription.Files, Key: key})

			require.NoError(t, err)
		})
	}
}

func TestSourceFiles_RefusesAnUnknownKey(t *testing.T) {
	err := file.New(fakeLocator{}).Admit(t.Context(), subscription.Scope{Kind: subscription.Files, Key: "nope"})

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestSourceFiles_SnapshotsNothing(t *testing.T) {
	snap, err := file.New(held()).Read(t.Context(), "thread-1")

	require.NoError(t, err)
	assert.Equal(t, topic.Snapshot{}, snap)
}
