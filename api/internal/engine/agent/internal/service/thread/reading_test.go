package thread_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestReadingSnapshot_ListsTheSpaceAtTheReadOffset(t *testing.T) {
	listed, offset, err := newReader(counted{offset: 7}).Snapshot(t.Context(), "s1")

	require.NoError(t, err)
	assert.Equal(t, []string{"t1"}, listed)
	assert.Equal(t, int64(7), offset)
}

func TestReadingSnapshot_AFailedOffsetNamesTheSpace(t *testing.T) {
	failure := errors.New("db down")

	_, _, err := newReader(counted{err: failure}).Snapshot(t.Context(), "s1")

	require.ErrorIs(t, err, failure)
	require.ErrorContains(t, err, "s1")
}

func TestReading_AnswersListDeletedWorkingAndCwd(t *testing.T) {
	reader := newReader(counted{})

	listed, listErr := reader.List(t.Context(), "s1")
	gone, goneErr := reader.Deleted(t.Context(), "gone")
	cwd, cwdErr := reader.Cwd(t.Context(), "t1")

	require.NoError(t, listErr)
	require.NoError(t, goneErr)
	require.NoError(t, cwdErr)
	assert.Len(t, listed, 1)
	assert.True(t, gone)
	assert.True(t, reader.IsWorking(domainthread.ID("t1")))
	assert.Equal(t, "/space", cwd)
}
