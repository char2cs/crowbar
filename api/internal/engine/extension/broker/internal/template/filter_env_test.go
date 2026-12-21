package template_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/template"
)

func TestCommandFilterEnv(t *testing.T) {
	listed := launch.Command{
		Program: "tool",
		Env: []string{
			"GIT_OPTIONAL_LOCKS", "PATH", "LD_PRELOAD", "DYLD_INSERT_LIBRARIES", "GIT_ASKPASS_COMMAND", "EDITOR_COMMAND",
		},
	}
	tests := []struct {
		name      string
		command   launch.Command
		variables []launch.Variable
		want      []launch.Variable
	}{
		{name: "none passed", command: listed},
		{
			name:      "listed kept",
			command:   listed,
			variables: []launch.Variable{{Name: "GIT_OPTIONAL_LOCKS", Value: "0"}},
			want:      []launch.Variable{{Name: "GIT_OPTIONAL_LOCKS", Value: "0"}},
		},
		{
			name:      "unlisted dropped",
			command:   listed,
			variables: []launch.Variable{{Name: "HOME", Value: "/x"}, {Name: "GIT_OPTIONAL_LOCKS", Value: "0"}},
			want:      []launch.Variable{{Name: "GIT_OPTIONAL_LOCKS", Value: "0"}},
		},
		{
			name:    "always dropped even when listed",
			command: listed,
			variables: []launch.Variable{
				{Name: "PATH", Value: "/evil"},
				{Name: "LD_PRELOAD", Value: "x.so"},
				{Name: "DYLD_INSERT_LIBRARIES", Value: "x.dylib"},
				{Name: "GIT_ASKPASS_COMMAND", Value: "x"},
				{Name: "EDITOR_COMMAND", Value: "x"},
			},
		},
		{
			name:      "empty list drops everything",
			command:   launch.Command{Program: "gh"},
			variables: []launch.Variable{{Name: "GH_TOKEN", Value: "t"}},
		},
		{
			name:      "name match is exact",
			command:   launch.Command{Program: "tool", Env: []string{"TOOL_HOME"}},
			variables: []launch.Variable{{Name: "tool_home", Value: "x"}, {Name: "TOOL_HOME_X", Value: "y"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, template.FilterEnv(tt.command, tt.variables))
		})
	}
}
