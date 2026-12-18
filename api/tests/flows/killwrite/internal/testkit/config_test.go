package testkit_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestConfig(t *testing.T) {
	tests := []struct {
		name  string
		flags []string
	}{
		{name: "no flags"},
		{name: "flags join the script name", flags: []string{fakedaemon.FlagTorn, fakedaemon.FlagLive}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			config := testkit.Config(t, tc.flags...)
			want := strings.Join(append([]string{fakedaemon.ScriptName}, tc.flags...), fakedaemon.ScriptSplit)
			require.Equal(t, want, config.BranchOutScript)
			require.NotEmpty(t, config.Binary.Path)
			require.Equal(t, "ext@2", config.Update.Package)
		})
	}
}
