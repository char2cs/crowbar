package refuse_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

type testDuplicateCase struct {
	name   string
	values []string
	bad    bool
}

func TestDuplicate(t *testing.T) {
	tests := []testDuplicateCase{
		{"none", nil, false},
		{"distinct", []string{"a", "b"}, false},
		{"repeated", []string{"a", "b", "a"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testDuplicateCase) run(
	t *testing.T,
) {
	err := refuse.Duplicate("k", tt.values)

	if tt.bad {
		assert.EqualError(t, err, "bad package: k: \"a\" is declared twice")
		return
	}
	require.NoError(t, err)
}
