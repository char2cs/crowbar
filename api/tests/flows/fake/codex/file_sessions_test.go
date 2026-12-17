package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
)

func TestFileSessionsOutliveTheProcessThatWroteThem(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, codex.NewFileSessions(dir).Remember("s"))
	require.True(t, codex.NewFileSessions(dir).Known("s"))
}
