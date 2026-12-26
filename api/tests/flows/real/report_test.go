package real_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/tests/flows/real"
)

func TestReport(t *testing.T) {
	cases := []struct {
		name   string
		files  map[string]string
		code   int
		output string
	}{
		{
			name:   "nothing present",
			code:   real.ExitNotRun,
			output: "not-run: claude credentials absent\nnot-run: codex credentials absent\nnot-run: hermes credentials absent\n",
		},
		{
			name:   "codex missing",
			files:  map[string]string{".claude/.credentials.json": "x", ".hermes/.env": "x"},
			code:   real.ExitNotRun,
			output: "not-run: codex credentials absent\n",
		},
		{
			name:  "ready",
			files: map[string]string{".claude/.credentials.json": "x", ".codex/auth.json": "x", ".hermes/.env": "x"},
			code:  real.ExitReady,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			assert.Equal(t, tc.code, real.Report(&out, seedHome(t, tc.files), real.Providers()))
			assert.Equal(t, tc.output, out.String())
		})
	}
}
