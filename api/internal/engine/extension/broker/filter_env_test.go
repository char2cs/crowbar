package broker_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
)

func TestFilterEnv(t *testing.T) {
	command := launch.Command{Program: "git", Env: []string{"GIT_OPTIONAL_LOCKS", "PATH"}}
	tests := []struct {
		name      string
		variables []launch.Variable
		want      []launch.Variable
	}{
		{
			name:      "listed variable kept and path dropped",
			variables: []launch.Variable{{Name: "GIT_OPTIONAL_LOCKS", Value: "0"}, {Name: "PATH", Value: "/x"}},
			want:      []launch.Variable{{Name: "GIT_OPTIONAL_LOCKS", Value: "0"}},
		},
		{
			name:      "unlisted variable dropped",
			variables: []launch.Variable{{Name: "HOME", Value: "/h"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, broker.FilterEnv(command, tt.variables))
		})
	}
}
