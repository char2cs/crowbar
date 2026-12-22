package vocabulary_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/vocabulary"
)

func TestEventRule_AFamilyPrefixAdmitsEveryFieldUnderIt(t *testing.T) {
	vocabulary, err := vocabulary.LoadVocabulary([]byte(testVocabulary))
	require.NoError(t, err)

	require.NoError(t, vocabulary.Validate("probe", map[string]map[string][]string{
		"permission": {"suggestion_label.a.b": {"x"}},
	}))
	require.Error(t, vocabulary.Validate("probe", map[string]map[string][]string{
		"permission": {"suggestion_other": {"x"}},
	}))
}
