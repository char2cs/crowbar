package double_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

type recorder struct {
	double.Reporter
	failures []string
}

func (r *recorder) Helper() {}

func (r *recorder) Fatalf(
	format string,
	_ ...any,
) {
	r.failures = append(r.failures, format)
}

func TestRequireEveryErrorChecksEachWantedError(t *testing.T) {
	errA := errors.New("a")
	errB := errors.New("b")
	tests := []struct {
		name     string
		err      error
		wants    []error
		wantFail bool
	}{
		{"no error wanted and none given", nil, nil, false},
		{"no error wanted but one given", errA, nil, true},
		{"all wanted errors present", errors.Join(errA, errB), []error{errA, errB}, false},
		{"a wanted error missing", errA, []error{errA, errB}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := &recorder{}
			double.RequireEveryError(r, tc.err, tc.wants)
			require.Equal(t, tc.wantFail, len(r.failures) > 0)
		})
	}
}

func TestNoArgsAndFixedDirAnswerConstants(t *testing.T) {
	require.Nil(t, double.NoArgs(scene.World{}))
	dir, err := double.FixedDir()
	require.NoError(t, err)
	require.Equal(t, "/tmp/dir", dir)
}
