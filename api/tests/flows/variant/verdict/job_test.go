package verdict_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func labelsOf(
	jobs []verdict.Job,
) (
	labels []string,
) {
	for _, job := range jobs {
		labels = append(labels, fmt.Sprintf("%s#%d", job.Case.ID, job.Repetition))
	}
	return labels
}

func TestRepeat(t *testing.T) {
	jobs := []verdict.Job{{Case: verdict.Case{ID: "UF-SPC-01"}}, {Case: verdict.Case{ID: "UF-SPC-02"}}}
	tests := []struct {
		name    string
		times   int
		want    []string
		wantErr error
	}{
		{name: "once", times: 1, want: []string{"UF-SPC-01#1", "UF-SPC-02#1"}},
		{name: "twice keeps the suite order", times: 2, want: []string{"UF-SPC-01#1", "UF-SPC-02#1", "UF-SPC-01#2", "UF-SPC-02#2"}},
		{name: "zero", times: 0, wantErr: verdict.ErrNoRepetition},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repeated, err := verdict.Repeat(jobs, tc.times)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, labelsOf(repeated))
		})
	}
}
