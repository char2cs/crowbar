package rule_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
)

func TestEventRule_AFamilyPrefixAdmitsEveryFieldUnderIt(t *testing.T) {
	vocabulary, err := rule.LoadVocabulary([]byte(testVocabulary))
	require.NoError(t, err)

	require.NoError(t, vocabulary.Validate("probe", map[string]map[string][]string{
		"permission": {"suggestion_label.a.b": {"x"}},
	}))
	require.Error(t, vocabulary.Validate("probe", map[string]map[string][]string{
		"permission": {"suggestion_other": {"x"}},
	}))
}
