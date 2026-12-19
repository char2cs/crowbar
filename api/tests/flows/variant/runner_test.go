package variant_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/boom"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/executor"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func TestRunnerReportsEachJobOnceInInputOrder(t *testing.T) {
	jobs := []verdict.Job{
		{Case: verdict.Case{ID: "UF-A-01"}},
		{Case: verdict.Case{ID: "UF-B-01"}},
		{Case: verdict.Case{ID: "UF-C-01"}},
	}
	exec := &executor.Scripted{Results: map[string]error{
		"UF-B-01": boom.Err,
		"UF-C-01": errors.Join(verdict.ErrSkipped, boom.Err),
	}}
	tests := []struct {
		name    string
		workers int
	}{
		{name: "one worker", workers: 1},
		{name: "more workers than jobs", workers: 8},
		{name: "no workers is one", workers: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			exec.Calls.Store(0)
			outcomes := variant.NewRunner(tc.workers, exec).Run(context.Background(), jobs)
			require.Len(t, outcomes, len(jobs))
			require.EqualValues(t, len(jobs), exec.Calls.Load())
			require.Equal(t, verdict.StatusPassed, outcomes[0].Status)
			require.Equal(t, verdict.StatusFailed, outcomes[1].Status)
			require.ErrorIs(t, outcomes[1].Err, boom.Err)
			require.Equal(t, verdict.StatusSkipped, outcomes[2].Status)
			require.Equal(t, jobs[2], outcomes[2].Job)
		})
	}
}

func TestRunnerNeverRetries(t *testing.T) {
	exec := &executor.Scripted{Results: map[string]error{"UF-A-01": boom.Err}}
	outcomes := variant.NewRunner(2, exec).Run(context.Background(), []verdict.Job{{Case: verdict.Case{ID: "UF-A-01"}}})
	require.Len(t, outcomes, 1)
	require.EqualValues(t, 1, exec.Calls.Load())
}

func TestRunnerWithNoJobs(t *testing.T) {
	require.Empty(t, variant.NewRunner(3, &executor.Scripted{}).Run(context.Background(), nil))
}
