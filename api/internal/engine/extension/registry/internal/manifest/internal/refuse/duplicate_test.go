package refuse_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func TestDuplicate(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		bad    bool
	}{
		{"none", nil, false},
		{"distinct", []string{"a", "b"}, false},
		{"repeated", []string{"a", "b", "a"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := refuse.Duplicate("k", tt.values)

			if tt.bad {
				assert.EqualError(t, err, "bad package: k: \"a\" is declared twice")
				return
			}
			require.NoError(t, err)
		})
	}
}
