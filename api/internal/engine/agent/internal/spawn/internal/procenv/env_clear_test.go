package procenv_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/procenv"

	"github.com/stretchr/testify/assert"
)

func TestClearEnv(t *testing.T) {
	tests := []struct {
		name    string
		environ []string
		names   []string
		want    []string
	}{
		{
			name:    "removes named variables only",
			environ: []string{"A=1", "CLAUDECODE=1", "B=2", "CLAUDE_CODE_CHILD_SESSION=x"},
			names:   []string{"CLAUDECODE", "CLAUDE_CODE_CHILD_SESSION"},
			want:    []string{"A=1", "B=2"},
		},
		{name: "no names copies", environ: []string{"A=1"}, want: []string{"A=1"}},
		{name: "entry without equals", environ: []string{"BARE", "A=1"}, names: []string{"BARE"}, want: []string{"A=1"}},
		{name: "empty environment stays empty", names: []string{"X"}, want: []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, procenv.ClearEnv(tc.environ, tc.names))
		})
	}
}

func TestClearEnv_NeverAliasesTheCallersSlice(t *testing.T) {
	environ := []string{"A=1"}

	got := procenv.ClearEnv(environ, nil)
	got[0] = "MUTATED=1"

	assert.Equal(t, []string{"A=1"}, environ)
}
