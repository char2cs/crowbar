package template_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/template"
)

func TestCommandFilterEnv(t *testing.T) {
	listed := brokermodel.Command{
		Program: "tool",
		Env: []string{
			"GIT_OPTIONAL_LOCKS", "PATH", "LD_PRELOAD", "DYLD_INSERT_LIBRARIES", "GIT_ASKPASS_COMMAND", "EDITOR_COMMAND",
		},
	}
	tests := []struct {
		name      string
		command   brokermodel.Command
		variables []brokermodel.Variable
		want      []brokermodel.Variable
	}{
		{name: "none passed", command: listed},
		{
			name:      "listed kept",
			command:   listed,
			variables: []brokermodel.Variable{{Name: "GIT_OPTIONAL_LOCKS", Value: "0"}},
			want:      []brokermodel.Variable{{Name: "GIT_OPTIONAL_LOCKS", Value: "0"}},
		},
		{
			name:      "unlisted dropped",
			command:   listed,
			variables: []brokermodel.Variable{{Name: "HOME", Value: "/x"}, {Name: "GIT_OPTIONAL_LOCKS", Value: "0"}},
			want:      []brokermodel.Variable{{Name: "GIT_OPTIONAL_LOCKS", Value: "0"}},
		},
		{
			name:    "always dropped even when listed",
			command: listed,
			variables: []brokermodel.Variable{
				{Name: "PATH", Value: "/evil"},
				{Name: "LD_PRELOAD", Value: "x.so"},
				{Name: "DYLD_INSERT_LIBRARIES", Value: "x.dylib"},
				{Name: "GIT_ASKPASS_COMMAND", Value: "x"},
				{Name: "EDITOR_COMMAND", Value: "x"},
			},
		},
		{
			name:      "empty list drops everything",
			command:   brokermodel.Command{Program: "gh"},
			variables: []brokermodel.Variable{{Name: "GH_TOKEN", Value: "t"}},
		},
		{
			name:      "name match is exact",
			command:   brokermodel.Command{Program: "tool", Env: []string{"TOOL_HOME"}},
			variables: []brokermodel.Variable{{Name: "tool_home", Value: "x"}, {Name: "TOOL_HOME_X", Value: "y"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, template.FilterEnv(tt.command, tt.variables))
		})
	}
}
