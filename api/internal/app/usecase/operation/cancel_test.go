package operation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestCancel(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		fake      *fake
		wantCode  problem.Code
		wantErr   error
		wantIDs   []string
		wantState domainoperation.State
	}{
		{name: "cancels", id: "op-1", fake: &fake{}, wantIDs: []string{"op-1"}, wantState: domainoperation.Cancelled},
		{name: "empty id", id: "", fake: &fake{}, wantCode: problem.InvalidArgument},
		{name: "repository error", id: "op-1", fake: &fake{err: errBoom}, wantErr: errBoom, wantIDs: []string{"op-1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, controller, _ := newUsecase(tc.fake)
			op, err := controller.Cancel(context.Background(), tc.id)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantIDs, tc.fake.cancelled)
			assert.Equal(t, tc.wantState, op.State)
		})
	}
}
