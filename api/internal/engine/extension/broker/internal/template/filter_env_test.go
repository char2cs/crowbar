package template_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/template"
)

func TestCommandFilterEnv(t *testing.T) {
	listed := template.Command{
		Program: "tool",
		Env: []string{
			"GIT_OPTIONAL_LOCKS", "PATH", "LD_PRELOAD", "DYLD_INSERT_LIBRARIES", "GIT_ASKPASS_COMMAND", "EDITOR_COMMAND",
		},
	}
	tests := []struct {
		name      string
		command   template.Command
		variables []template.Variable
		want      []template.Variable
	}{
		{name: "none passed", command: listed},
		{
			name:      "listed kept",
			command:   listed,
			variables: []template.Variable{{Name: "GIT_OPTIONAL_LOCKS", Value: "0"}},
			want:      []template.Variable{{Name: "GIT_OPTIONAL_LOCKS", Value: "0"}},
		},
		{
			name:      "unlisted dropped",
			command:   listed,
			variables: []template.Variable{{Name: "HOME", Value: "/x"}, {Name: "GIT_OPTIONAL_LOCKS", Value: "0"}},
			want:      []template.Variable{{Name: "GIT_OPTIONAL_LOCKS", Value: "0"}},
		},
		{
			name:    "always dropped even when listed",
			command: listed,
			variables: []template.Variable{
				{Name: "PATH", Value: "/evil"},
				{Name: "LD_PRELOAD", Value: "x.so"},
				{Name: "DYLD_INSERT_LIBRARIES", Value: "x.dylib"},
				{Name: "GIT_ASKPASS_COMMAND", Value: "x"},
				{Name: "EDITOR_COMMAND", Value: "x"},
			},
		},
		{
			name:      "empty list drops everything",
			command:   template.Command{Program: "gh"},
			variables: []template.Variable{{Name: "GH_TOKEN", Value: "t"}},
		},
		{
			name:      "name match is exact",
			command:   template.Command{Program: "tool", Env: []string{"TOOL_HOME"}},
			variables: []template.Variable{{Name: "tool_home", Value: "x"}, {Name: "TOOL_HOME_X", Value: "y"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.command.FilterEnv(tt.variables))
		})
	}
}
