package activation

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func TestFooterRunNeedsAnEngine(t *testing.T) {
	spec := engine.Spec{}
	spec.Home.Logs = t.TempDir()
	spec.Binary = brokenConfig(t).Binary
	_, _, err := footerRun(context.Background(), spec, session.Target{})
	require.ErrorContains(t, err, "footer run")
	_, err = seed(context.Background(), spec, "/repo")
	require.ErrorContains(t, err, "seed")
}
