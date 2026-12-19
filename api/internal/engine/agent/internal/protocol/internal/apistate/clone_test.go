package apistate_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apistate"

	"github.com/stretchr/testify/assert"
)

func TestCloneValuesIsIndependent(t *testing.T) {
	tests := []struct {
		name string
		in   map[string]string
	}{
		{"nil map", nil},
		{"filled map", map[string]string{"a": "1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := apistate.CloneValues(tc.in)
			out["new"] = "x"

			assert.NotContains(t, tc.in, "new")
			for key, value := range tc.in {
				assert.Equal(t, value, out[key])
			}
		})
	}
}
