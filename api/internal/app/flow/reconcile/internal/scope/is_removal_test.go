package scope_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/scope"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
)

func TestIsRemoval(t *testing.T) {
	tests := []struct {
		name string
		op   domainoperation.Operation
		want bool
	}{
		{name: "an operation with an action", op: domainoperation.Operation{Kind: "repo.delete", Action: &call.Action{}}, want: true},
		{name: "a thread create with an action", op: domainoperation.Operation{Kind: domainoperation.ThreadCreate, Action: &call.Action{}}},
		{name: "an operation without an action", op: domainoperation.Operation{Kind: "repo.delete"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, scope.IsRemoval(tc.op))
		})
	}
}
