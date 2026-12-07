package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestOperationItemViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source operation.Item
		want   model.OperationItemView
	}{
		{
			"running item",
			operation.Item{ID: "i1", Label: "clone", State: operation.Running},
			model.OperationItemView{ID: "i1", Label: "clone", State: "running"},
		},
		{
			"failed item",
			operation.Item{
				ID: "i2", Label: "push", State: operation.Failed,
				Error: &problem.Problem{Code: problem.Timeout, Message: "slow"},
			},
			model.OperationItemView{
				ID: "i2", Label: "push", State: "failed",
				Error: &model.OperationProblemView{Code: "timeout", Message: "slow"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.OperationItemViewOf(tc.source))
		})
	}
}
