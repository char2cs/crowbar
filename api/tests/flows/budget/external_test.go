package budget_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/budget"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
)

const namedTests = `package named

import (
	"testing"
	"time"
)

func TestPasses(t *testing.T) {}

func TestFails(t *testing.T) { t.Fail() }

func TestSkips(t *testing.T) { t.SkipNow() }

func BenchmarkSlow(b *testing.B) {
	for range b.N {
	}
	b.ReportMetric(float64(time.Second.Microseconds()), "p95-us")
}

func BenchmarkSilent(b *testing.B) {}
`

func namedModule(
	t *testing.T,
) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module named\n\ngo 1.26\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "named_test.go"), []byte(namedTests), 0o600))
	return dir
}

func TestSuiteJudgesTheNamedTests(t *testing.T) {
	module := namedModule(t)
	tests := []struct {
		name      string
		test      string
		benchmark bool
		limit     time.Duration
		wantErr   string
	}{
		{name: "a passing test", test: "TestPasses", limit: time.Minute},
		{name: "a failing test", test: "TestFails", limit: time.Minute, wantErr: "exit status 1"},
		{name: "a skipped test", test: "TestSkips", limit: time.Minute, wantErr: "reported no number"},
		{name: "a benchmark within its row", test: "BenchmarkSlow", benchmark: true, limit: time.Second},
		{name: "a benchmark over its row", test: "BenchmarkSlow", benchmark: true, limit: time.Millisecond, wantErr: "over the 1ms budget"},
		{name: "a benchmark without a number", test: "BenchmarkSilent", benchmark: true, limit: time.Second, wantErr: "reported no number"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			row := limit.Row{Name: tc.test, Limit: int64(tc.limit), Percentile: limit.Percentile, Package: ".", Test: tc.test, Benchmark: tc.benchmark}
			verdicts, err := budget.NewSuite([]limit.Row{row}, module).Run(context.Background())
			require.NoError(t, err)
			require.Len(t, verdicts, 1)
			requireJudged(t, verdicts[0].Err(), tc.wantErr)
		})
	}
}

func requireJudged(
	t *testing.T,
	err error,
	want string,
) {
	t.Helper()
	if want == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, want)
}
