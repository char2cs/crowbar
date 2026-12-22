package check_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
)

type testNamesCase struct {
	name  string
	names []string
	bad   bool
}

func TestNames(t *testing.T) {
	tests := []testNamesCase{
		{"allowed", []string{"a", "b"}, false},
		{"empty", nil, false},
		{"unknown", []string{"a", "z"}, true},
		{"repeated", []string{"a", "a"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testNamesCase) run(
	t *testing.T,
) {
	err := check.Names("contributes.slots", tt.names, "a", "b")

	if tt.bad {
		require.ErrorIs(t, err, check.ErrRejected)
		return
	}
	require.NoError(t, err)
}

func TestDuplicateNamesTheRepeatedValue(t *testing.T) {
	err := check.Duplicate("k", []string{"x", "y", "x"})

	assert.EqualError(t, err, "bad contribution: k: \"x\" is declared twice")
}
