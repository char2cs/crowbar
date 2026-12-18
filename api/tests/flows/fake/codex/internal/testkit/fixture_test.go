package testkit_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestFixtureParams(t *testing.T) {
	params := testkit.FixtureParams(t, "account_rateLimits_updated.json")
	require.NotNil(t, params)
}

func TestRequireShape(t *testing.T) {
	ours := map[string]any{"a": map[string]any{"b": 1}, "list": []any{map[string]any{"c": 1}}}
	recorded := map[string]any{"a": map[string]any{"b": 2, "extra": 3}, "list": []any{map[string]any{"c": 9}}, "more": 1}
	testkit.RequireShape(t, "root", ours, recorded)
	testkit.RequireShape(t, "nothing recorded", ours, nil)
}
