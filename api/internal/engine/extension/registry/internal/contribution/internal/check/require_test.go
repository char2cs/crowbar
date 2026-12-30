package check_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
)

type testChecksRejectWithTheirKeyCase struct {
	name string
	err  error
	bad  bool
}

func TestChecksRejectWithTheirKey(t *testing.T) {
	tests := []testChecksRejectWithTheirKeyCase{
		{"fields filled", check.Fields(check.Field{Key: "k", Value: "v"}), false},
		{"field blank", check.Fields(check.Field{Key: "k", Value: "  "}), true},
		{"one of match", check.OneOf("k", "a", "a", "b"), false},
		{"one of miss", check.OneOf("k", "c", "a", "b"), true},
		{"token valid", check.Token("k", "git.rename-1_x"), false},
		{"token empty", check.Token("k", ""), true},
		{"token with space", check.Token("k", "a b"), true},
		{"declared empty is skipped", check.Declared("k", "", nil), false},
		{"declared present", check.Declared("k", "a", []string{"a"}), false},
		{"declared absent", check.Declared("k", "b", []string{"a"}), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testChecksRejectWithTheirKeyCase) run(
	t *testing.T,
) {
	if tt.bad {
		require.ErrorIs(t, tt.err, check.ErrRejected)
		return
	}
	require.NoError(t, tt.err)
}

func TestPlaces(t *testing.T) {
	require.NoError(t, check.Places("k", []string{"a"}, "a"))
	require.ErrorIs(t, check.Places("k", nil, "a"), check.ErrRejected)
	require.ErrorIs(t, check.Places("k", []string{"b"}, "a"), check.ErrRejected)
}
