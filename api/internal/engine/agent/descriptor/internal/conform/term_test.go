package conform

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const termDeadline = 10 * time.Second

func TestTerm_AnExitIsReportedWithTheOutputDrained(t *testing.T) {
	script := `i=0; while [ $i -lt 2000 ]; do echo "line $i of boot noise"; i=$((i+1)); done; echo "config is corrupt"; exit 3`
	terminal, err := startTerm(t.Context(), []string{"/bin/sh", "-c", script}, nil, t.TempDir())
	require.NoError(t, err)
	defer terminal.close()

	ended, code := terminal.exited(termDeadline)

	shown := terminal.text()
	require.True(t, ended)
	assert.Equal(t, 3, code)
	assert.True(t, strings.HasSuffix(strings.TrimSpace(shown), "config is corrupt"),
		"the exit is reported before the CLI's last output was read: %q", tail(shown, 80))
}

func TestTerm_AnEmptyArgvIsRefused(t *testing.T) {
	_, err := startTerm(t.Context(), nil, nil, t.TempDir())

	require.ErrorIs(t, err, errEmptyArgv)
}

func TestTerm_ACommandThatDoesNotExistIsRefused(t *testing.T) {
	_, err := startTerm(t.Context(), []string{"/nonexistent/cli"}, nil, t.TempDir())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "/nonexistent/cli")
}

func TestTerm_TypedKeysReachTheCLI(t *testing.T) {
	terminal, err := startTerm(t.Context(), []string{"/bin/sh", "-c", `read line; echo "typed:$line"`}, nil, t.TempDir())
	require.NoError(t, err)
	defer terminal.close()
	require.NoError(t, terminal.send("hello\r"))

	ended, code := terminal.exited(termDeadline)

	require.True(t, ended)
	assert.Zero(t, code)
	assert.Contains(t, terminal.text(), "typed:hello")
}

func TestTerm_TerminalQueriesAreAnswered(t *testing.T) {
	cases := map[string]struct {
		query string
		reply string
		count string
	}{
		"cursor position": {`\033[6n`, "1 ; 1 R", "6"},
		"device":          {`\033[c`, "? 1 ; 2 c", "7"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			script := "stty raw -echo; printf '" + tc.query + "'; dd bs=1 count=" + tc.count + " 2>/dev/null | od -An -c"
			terminal, err := startTerm(t.Context(), []string{"/bin/sh", "-c", script}, nil, t.TempDir())
			require.NoError(t, err)
			defer terminal.close()

			ended, _ := terminal.exited(termDeadline)

			require.True(t, ended)
			assert.Contains(t, terminal.text(), tc.reply)
		})
	}
}

func TestTerm_CloseKillsTheWholeProcessGroup(t *testing.T) {
	terminal, err := startTerm(t.Context(), []string{"/bin/sh", "-c", "sleep 30 & wait"}, nil, t.TempDir())
	require.NoError(t, err)

	terminal.close()

	ended, _ := terminal.exited(termDeadline)
	assert.True(t, ended)
}
