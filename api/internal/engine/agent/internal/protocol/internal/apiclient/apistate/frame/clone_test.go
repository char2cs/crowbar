package frame_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate/frame"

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
			out := frame.CloneValues(tc.in)
			out["new"] = "x"

			assert.NotContains(t, tc.in, "new")
			assert.Subset(t, out, tc.in)
		})
	}
}
