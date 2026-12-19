package world

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/stretchr/testify/require"
)

func Recording(
	t *testing.T,
	state string,
) (
	screen terminal.ScreenState,
) {
	t.Helper()
	_, here, _, _ := runtime.Caller(0)
	base := filepath.Join(filepath.Dir(here), "..", "..", "testdata", "claude-composer-") + state + "-2.1.325"
	text, err := os.ReadFile(base + ".screen")
	require.NoError(t, err)
	cursor, err := os.ReadFile(base + ".cursor")
	require.NoError(t, err)
	screen = terminal.ScreenState{Text: string(text)}
	_, err = fmt.Sscanf(string(cursor), "%d %d %t", &screen.CursorRow, &screen.CursorCol, &screen.BracketedPaste)
	require.NoError(t, err)
	mask, err := os.ReadFile(base + ".faint")
	if errors.Is(err, os.ErrNotExist) {
		return screen
	}
	require.NoError(t, err)
	for _, row := range strings.Split(string(mask), "\n") {
		screen.Faint = append(screen.Faint, FaintRow(row))
	}
	return screen
}

func FaintRow(
	mask string,
) (
	row []bool,
) {
	row = make([]bool, len(mask))
	for i := range mask {
		row[i] = mask[i] == 'f'
	}
	return row
}
