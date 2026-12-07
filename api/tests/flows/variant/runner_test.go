package variant_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

var errBoom = errors.New("boom")

type scriptedExecutor struct {
	results map[string]error
	calls   atomic.Int64
}

func (e *scriptedExecutor) Execute(
	_ context.Context,
	job variant.Job,
) error {
	e.calls.Add(1)
	return e.results[string(job.Case.ID)]
}

func TestRunnerReportsEachJobOnceInInputOrder(t *testing.T) {
	jobs := []variant.Job{
		{Case: variant.Case{ID: "UF-A-01"}},
		{Case: variant.Case{ID: "UF-B-01"}},
		{Case: variant.Case{ID: "UF-C-01"}},
	}
	exec := &scriptedExecutor{results: map[string]error{
		"UF-B-01": errBoom,
		"UF-C-01": errors.Join(variant.ErrSkipped, errBoom),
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
			exec.calls.Store(0)
			outcomes := variant.NewRunner(tc.workers, exec).Run(context.Background(), jobs)
			require.Len(t, outcomes, len(jobs))
			require.EqualValues(t, len(jobs), exec.calls.Load())
			require.Equal(t, variant.StatusPassed, outcomes[0].Status)
			require.Equal(t, variant.StatusFailed, outcomes[1].Status)
			require.ErrorIs(t, outcomes[1].Err, errBoom)
			require.Equal(t, variant.StatusSkipped, outcomes[2].Status)
			require.Equal(t, jobs[2], outcomes[2].Job)
		})
	}
}

func TestRunnerNeverRetries(t *testing.T) {
	exec := &scriptedExecutor{results: map[string]error{"UF-A-01": errBoom}}
	outcomes := variant.NewRunner(2, exec).Run(context.Background(), []variant.Job{{Case: variant.Case{ID: "UF-A-01"}}})
	require.Len(t, outcomes, 1)
	require.EqualValues(t, 1, exec.calls.Load())
}

func TestRunnerWithNoJobs(t *testing.T) {
	require.Empty(t, variant.NewRunner(3, &scriptedExecutor{}).Run(context.Background(), nil))
}
