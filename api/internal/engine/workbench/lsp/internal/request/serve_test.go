package request_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequests_UnsupportedFileAnswersEmptyWithoutError(t *testing.T) {
	fake := NewServer(`{"items":[]}`)
	r := NewRig(fake)

	raw, err := r.Requests.Hover(context.Background(), Cwd, Tree, "/tree/notes.unknownext", Pos())
	require.NoError(t, err)
	assert.Nil(t, raw)

	locs, err := r.Requests.Definition(context.Background(), Cwd, Tree, "/tree/notes.unknownext", Pos())
	require.NoError(t, err)
	assert.Nil(t, locs)

	assert.Empty(t, fake.Requests())
	assert.Equal(t, 0, r.SpawnCount())
}

func TestRequests_TimeOutOnAWedgedServer(t *testing.T) {
	fake := NewServer(NullResult)
	fake.Wedged = true
	r := NewTimedRig(fake, WedgedTimeout)

	_, err := r.Requests.Completion(context.Background(), Cwd, Tree, GoFile, Pos())

	require.Error(t, err)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}
