package shell_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

type configCase struct {
	name string
	env  map[string]string
	want shell.Config
}

func checkConfig(
	t *testing.T,
	tc configCase,
) {
	t.Helper()
	lookup := func(key string) string { return tc.env[key] }
	got := shell.ConfigFromEnv(lookup, daemon.Binary{Path: "/bin/crowbar"}, engine.Timeouts{})
	require.Equal(t, tc.want, got)
}

func TestConfigFromEnvReadsTheShellSettings(t *testing.T) {
	tests := []configCase{
		{name: "unset", want: shell.Config{APIBinary: "/bin/crowbar"}},
		{
			name: "all set and trimmed",
			env: map[string]string{
				shell.EnvBinary:   " /bin/shell ",
				shell.EnvXvfb:     "/usr/bin/Xvfb",
				shell.EnvDBus:     " /usr/bin/dbus-daemon ",
				shell.EnvPanesDir: "/panes",
				shell.EnvPane:     "p1",
			},
			want: shell.Config{Binary: "/bin/shell", Xvfb: "/usr/bin/Xvfb", DBus: "/usr/bin/dbus-daemon", APIBinary: "/bin/crowbar", PanesDir: "/panes", Pane: "p1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkConfig(t, tc)
		})
	}
}
