package operationview_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/operationview"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestOperationItemViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source operation.Item
		want   operationview.ItemView
	}{
		{
			"running item",
			operation.Item{ID: "i1", Label: "clone", State: operation.Running},
			operationview.ItemView{ID: "i1", Label: "clone", State: "running"},
		},
		{
			"failed item",
			operation.Item{
				ID: "i2", Label: "push", State: operation.Failed,
				Error: &problem.Problem{Code: problem.Timeout, Message: "slow"},
			},
			operationview.ItemView{
				ID: "i2", Label: "push", State: "failed",
				Error: &operationview.ProblemView{Code: "timeout", Message: "slow"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, operationview.ItemViewOf(tc.source))
		})
	}
}
