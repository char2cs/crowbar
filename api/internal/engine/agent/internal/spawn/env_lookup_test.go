package spawn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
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
			value, found := spawn.LookupEnv(tc.environ, "PATH")

			assert.Equal(t, tc.wantValue, value)
			assert.Equal(t, tc.wantFound, found)
		})
	}
}
