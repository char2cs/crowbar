package procenv_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/procenv"

	"github.com/stretchr/testify/assert"
)

func TestReplaceEnv(t *testing.T) {
	tests := []struct {
		name    string
		environ []string
		want    []string
	}{
		{name: "leaves exactly one entry", environ: []string{"PWD=/old", "A=1", "PWD=/older"}, want: []string{"A=1", "PWD=/new"}},
		{name: "does not match on prefix", environ: []string{"PWDX=keep"}, want: []string{"PWDX=keep", "PWD=/new"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, procenv.ReplaceEnv(tc.environ, "PWD", "/new"))
		})
	}
}
