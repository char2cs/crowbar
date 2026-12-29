package testkit_test

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/testkit"
)

func TestAnsweringTerminal_AnswersAStatusQueryOnTheKeyboard(t *testing.T) {
	keyboard, keys := io.Pipe()
	var shown strings.Builder
	screen := terminal.NewScreen(testkit.AnsweringTerminal{Out: &shown, Keys: keys})

	screen.Paint("half" + terminal.StatusQuery)

	answer := make([]byte, len(terminal.StatusReport))
	_, err := io.ReadFull(keyboard, answer)
	require.NoError(t, err)
	require.Equal(t, terminal.StatusReport, string(answer))
	require.Contains(t, shown.String(), "half")
}
