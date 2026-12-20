package testkit_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
)

func TestConfig(t *testing.T) {
	tests := []struct {
		name  string
		flags []string
	}{
		{name: "no flags"},
		{name: "flags join the script name", flags: []string{serving.Torn, serving.Live}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			config := testkit.Config(t, tc.flags...)
			want := strings.Join(append([]string{serving.ScriptName}, tc.flags...), serving.ScriptSplit)
			require.Equal(t, want, config.BranchOutScript)
			require.NotEmpty(t, config.Binary.Path)
			require.Equal(t, "ext@2", config.Update.Package)
		})
	}
}
