package ledgercorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/tests/migration/ledgercorpus"
)

func TestNotes_RemembersWhatWasNoted(t *testing.T) {
	notes := ledgercorpus.Notes{Marks: ledgercorpus.Marks{}, Notes: map[string]tally.Note{}}

	require.NoError(t, notes.Note("k", tally.Note{Detail: "d"}))
	got, ok := notes.Noted("k")

	require.True(t, ok)
	assert.Equal(t, "d", got.Detail)
}
