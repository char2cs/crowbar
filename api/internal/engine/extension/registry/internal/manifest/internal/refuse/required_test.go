package refuse_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

type testChecksRejectWithTheirKeyCase struct {
	name string
	err  error
	bad  bool
}

func TestChecksRejectWithTheirKey(t *testing.T) {
	tests := []testChecksRejectWithTheirKeyCase{
		{"fields filled", refuse.Fields(refuse.Required{Key: "k", Value: "v"}), false},
		{"field blank", refuse.Fields(refuse.Required{Key: "k", Value: " "}), true},
		{"one of match", refuse.OneOf("k", "a", "a", "b"), false},
		{"one of miss", refuse.OneOf("k", "c", "a", "b"), true},
		{"names allowed", refuse.Names("k", []string{"a"}, "a", "b"), false},
		{"names unknown", refuse.Names("k", []string{"c"}, "a", "b"), true},
		{"names repeated", refuse.Names("k", []string{"a", "a"}, "a", "b"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testChecksRejectWithTheirKeyCase) run(
	t *testing.T,
) {
	if tt.bad {
		require.ErrorIs(t, tt.err, refuse.ErrBadPackage)
		return
	}
	require.NoError(t, tt.err)
}

func TestMissing(t *testing.T) {
	assert.Equal(t, refuse.BadPackage{Key: "k", Reason: "is required"}, refuse.Missing("k"))
}
