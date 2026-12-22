package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
)

func TestBoundNamesTheFirstUnboundDependency(t *testing.T) {
	tests := []struct {
		name string
		deps lifecycle.Deps
		want string
	}{
		{name: "nothing bound names the config", deps: lifecycle.Deps{}, want: "dependency Config is not bound"},
		{
			name: "a bound config names the next field",
			deps: lifecycle.Deps{Config: environment.Config{Home: "home"}},
			want: "dependency BinPath is not bound",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := lifecycle.New(tc.deps)
			require.ErrorContains(t, err, tc.want)
		})
	}
}
