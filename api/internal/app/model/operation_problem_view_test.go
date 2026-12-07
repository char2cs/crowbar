package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestOperationProblemViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source *problem.Problem
		want   *model.OperationProblemView
	}{
		{"none", nil, nil},
		{
			"problem",
			&problem.Problem{Code: problem.NotFound, Message: "gone"},
			&model.OperationProblemView{Code: "not_found", Message: "gone"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.OperationProblemViewOf(tc.source))
		})
	}
}
