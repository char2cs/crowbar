package terminal_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func runWithEnv(
	t *testing.T,
	env []string,
	script string,
) string {
	t.Helper()
	engine := newEngine(t)
	reports := make(chan exitReport, 1)
	_, err := engine.CreateCommand(
		context.Background(),
		spaceFixtureID,
		t.TempDir(),
		[]string{"/bin/sh", "-c", script},
		env,
		exitCollector(reports),
	)
	require.NoError(t, err)
	return (<-reports).screen
}

func TestCreateCommand_AppliesTerminalDefaults(t *testing.T) {
	tests := []struct {
		name string
		env  []string
		want string
	}{
		{name: "adds missing", env: []string{"PATH=" + os.Getenv("PATH")}, want: "T=xterm-256color C=truecolor"},
		{name: "keeps provided", env: []string{"PATH=" + os.Getenv("PATH"), "TERM=vt100", "COLORTERM=24bit"}, want: "T=vt100 C=24bit"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			screen := runWithEnv(t, tt.env, `echo "T=$TERM C=$COLORTERM"`)

			assert.Contains(t, screen, tt.want)
		})
	}
}

func TestCreateCommand_DefaultsLocaleOnlyWhenAbsent(t *testing.T) {
	tests := []struct {
		name string
		env  []string
		want string
	}{
		{name: "absent", env: []string{"PATH=" + os.Getenv("PATH")}, want: "L=C.UTF-8"},
		{name: "provided", env: []string{"PATH=" + os.Getenv("PATH"), "LANG=fr_FR.UTF-8"}, want: "L=fr_FR.UTF-8"},
		{name: "lc_all counts", env: []string{"PATH=" + os.Getenv("PATH"), "LC_ALL=de_DE.UTF-8"}, want: "L="},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			screen := runWithEnv(t, tt.env, `echo "L=$LANG"`)

			assert.Contains(t, screen, tt.want)
		})
	}
}

func TestCreate_ForcesTerminalEnvironment(t *testing.T) {
	t.Setenv("TERM", "dumb")
	t.Setenv("COLORTERM", "")
	engine := newEngine(t)
	id := createProfiled(t, engine, "echo forced-$TERM-$COLORTERM")
	conn := newFakeConn()
	go func() { _ = engine.Attach(context.Background(), id, conn, conn) }()
	t.Cleanup(func() { _ = conn.Close() })

	conn.awaitOutput(t, "forced-xterm-256color-truecolor")
}
