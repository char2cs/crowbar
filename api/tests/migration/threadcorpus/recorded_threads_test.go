package threadcorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	"github.com/char2cs/crowbar/api/tests/migration/threadcorpus"
)

func TestRecordedThreads_CountsItsCloses(t *testing.T) {
	recorded := threadcorpus.NewRecordedThreads()

	require.NoError(t, recorded.PutThread(t.Context(), intake.ThreadWrite{}))
	require.NoError(t, recorded.Close())

	assert.Equal(t, 1, recorded.Closed)
}
