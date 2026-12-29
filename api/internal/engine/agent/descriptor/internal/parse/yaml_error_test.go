package parse_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
)

func TestYAMLError_IsWhatParsingAnswersForUnreadableYAML(t *testing.T) {
	_, err := parse.Parse([]byte("id: ["))

	var failed *parse.YAMLError
	require.ErrorAs(t, err, &failed)
	require.EqualError(t, failed, failed.Err.Error())
	require.ErrorIs(t, failed, failed.Err)
}
