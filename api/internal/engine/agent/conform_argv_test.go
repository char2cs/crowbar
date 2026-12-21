package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestConformArgv(t *testing.T) {
	tests := []struct {
		name      string
		provider  string
		dialed    bool
		served    bool
		firstWord string
	}{
		{"hooks provider declares no serve", claude, false, false, ""},
		{"stdio provider serves", "codex", false, true, "codex"},
		{"websocket provider is dialed", "hermes", true, false, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runtime, err := agent.NewRuntimeFactory().Runtime(t.Context(), shippedDescriptor(t, tc.provider))
			require.NoError(t, err)

			argv, served := runtime.Argv.APIServeArgv(template.Values{Cwd: t.TempDir(), Tmp: t.TempDir()})

			assert.Equal(t, tc.dialed, runtime.Argv.APIDialed())
			assert.Equal(t, tc.served, served)
			assert.Equal(t, tc.firstWord, firstOf(argv))
		})
	}
}

func firstOf(argv []string) string {
	if len(argv) == 0 {
		return ""
	}
	return argv[0]
}
