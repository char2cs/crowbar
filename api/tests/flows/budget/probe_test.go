package budget_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/budget"
)

const runDeadline = 30 * time.Minute

func TestBudgets(t *testing.T) {
	config, err := budget.ConfigFromEnv(os.Getenv)
	if err != nil {
		t.Skipf("budgets run against a built crowbar on a dedicated runner: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), runDeadline)
	defer cancel()
	results, err := budget.NewProbe(config, t.TempDir()).Run(ctx)
	require.NoError(t, err)
	tests := []struct {
		name    string
		samples budget.Samples
		limit   time.Duration
	}{
		{name: "cold activation", samples: results.Cold, limit: budget.ColdActivation},
		{name: "new-thread footer slot", samples: results.Slot, limit: budget.SlotFooter},
		{name: "install-time compile", samples: results.Install, limit: budget.InstallCompile},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, budget.Check(tc.name, tc.samples, tc.limit))
		})
	}
}
