package vocabulary_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/vocabulary"
)

func TestLoadVocabulary_RejectsAVocabularyThatIsEmptyOrMalformed(t *testing.T) {
	testCases := []struct {
		name    string
		raw     string
		wantMsg string
	}{
		{"no events", "version: 3\n", "declares no events"},
		{"unknown direction", "events:\n  x:\n    direction: sideways\n", `event "x" has direction "sideways"`},
		{"malformed yaml", "events: [", "schema: vocabulary"},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := vocabulary.LoadVocabulary([]byte(tc.raw))

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestLoad_ReturnsTheEmbeddedVocabulary(t *testing.T) {
	v, err := vocabulary.Load()

	require.NoError(t, err)
	assert.Equal(t, 3, v.Version)
	assert.Contains(t, v.Events, "session_start")
	assert.Equal(t, "in", v.Events["session_start"].Direction)
}
