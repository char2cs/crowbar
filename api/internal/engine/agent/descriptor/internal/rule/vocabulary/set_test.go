package vocabulary_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/vocabulary"
)

const testVocabulary = `
version: 3
events:
  session_start:
    direction: in
    required: [session_id]
    optional: [model]
  permission:
    direction: ask
    required: []
    optional: [suggestion_label.*]
`

func TestVocabulary_ValidateAcceptsEveryDeclaredField(t *testing.T) {
	vocabulary, err := vocabulary.LoadVocabulary([]byte(testVocabulary))
	require.NoError(t, err)

	err = vocabulary.Validate("probe", map[string]map[string][]string{
		"session_start": {"session_id": {"s1"}, "model": {"m"}},
		"permission":    {"suggestion_label.allow": {"Allow"}},
	})

	require.NoError(t, err)
}

func TestVocabulary_ValidateRejectsAnEventOutsideTheClosedVocabulary(t *testing.T) {
	testCases := []struct {
		name    string
		events  map[string]map[string][]string
		wantMsg string
	}{
		{
			"unknown event",
			map[string]map[string][]string{"teleport": {}},
			`unknown event "teleport"`,
		},
		{
			"a required field left unmapped",
			map[string]map[string][]string{"session_start": {"model": {"m"}}},
			`must map "session_id"`,
		},
		{
			"a field the event does not declare",
			map[string]map[string][]string{"session_start": {"session_id": {"s1"}, "vibes": {"v"}}},
			`declares no field "vibes"`,
		},
	}
	vocabulary, err := vocabulary.LoadVocabulary([]byte(testVocabulary))
	require.NoError(t, err)
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := vocabulary.Validate("probe", tc.events)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}
