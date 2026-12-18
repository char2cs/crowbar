package budget_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/budget"
)

const runDeadline = 30 * time.Minute

func TestBudgets(t *testing.T) {
	config, err := limit.ConfigFromEnv(os.Getenv)
	if err != nil {
		t.Skipf("budgets run against a built crowbar on a dedicated runner: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), runDeadline)
	defer cancel()
	results, err := budget.NewProbe(config, t.TempDir()).Run(ctx)
	require.NoError(t, err)
	tests := []struct {
		name    string
		samples limit.Samples
		limit   time.Duration
	}{
		{name: "cold activation", samples: results.Cold, limit: limit.ColdActivation},
		{name: "new-thread footer slot", samples: results.Slot, limit: limit.SlotFooter},
		{name: "install-time compile", samples: results.Install, limit: limit.InstallCompile},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, limit.Check(tc.name, tc.samples, tc.limit))
		})
	}
}
