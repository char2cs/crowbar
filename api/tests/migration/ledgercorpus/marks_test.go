package ledgercorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/tests/migration/ledgercorpus"
)

func TestMarks_RemembersWhatWasMarked(t *testing.T) {
	marks := ledgercorpus.Marks{}

	require.NoError(t, marks.Mark("k", tally.Counts{"n": 1}))
	got, ok := marks.Marked("k")

	require.True(t, ok)
	assert.Equal(t, tally.Counts{"n": 1}, got)
}
