package procenv_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/procenv"

	"github.com/stretchr/testify/assert"
)

func TestLookupEnv(t *testing.T) {
	tests := []struct {
		name      string
		environ   []string
		wantValue string
		wantFound bool
	}{
		{name: "last entry wins", environ: []string{"PATH=/a", "PATH=/b"}, wantValue: "/b", wantFound: true},
		{name: "missing", environ: []string{"A=1"}},
		{name: "empty value is present", environ: []string{"PATH="}, wantFound: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			value, found := procenv.LookupEnv(tc.environ, "PATH")

			assert.Equal(t, tc.wantValue, value)
			assert.Equal(t, tc.wantFound, found)
		})
	}
}
