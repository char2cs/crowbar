package operationview_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/operationview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestOperationProblemViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source *problem.Problem
		want   *operationview.ProblemView
	}{
		{"none", nil, nil},
		{
			"problem",
			&problem.Problem{Code: problem.NotFound, Message: "gone"},
			&operationview.ProblemView{Code: "not_found", Message: "gone"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, operationview.ProblemViewOf(tc.source))
		})
	}
}
