package tx_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestWhileOpen(t *testing.T) {
	t.Parallel()

	tests := []whileOpenCase{
		{name: "mutates, renews and touches an open operation", state: domainoperation.Running, wantLabel: "renamed"},
		{
			name:      "refuses a settled operation and leaves it alone",
			state:     domainoperation.Succeeded,
			wantError: "operation op-1: cannot rename while succeeded: ",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type whileOpenCase struct {
	name      string
	state     domainoperation.State
	wantLabel string
	wantError string
}

func (c whileOpenCase) check(t *testing.T) {
	t.Parallel()

	op := operationAt("op-1", c.state, baseTime())
	change := tx.WhileOpen("rename", func(op domainoperation.Operation) domainoperation.Operation {
		op.Label = "renamed"
		return op
	})
	now := baseTime().Add(domainoperation.DefaultLeaseTerm)

	changed, err := change(op, now)

	assert.Equal(t, c.wantLabel, changed.Label)
	if c.wantError != "" {
		require.ErrorIs(t, err, problem.ErrConflict)
		assert.Equal(t, c.wantError+problem.ErrConflict.Error(), err.Error())
		assert.Equal(t, op, changed)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, op.Version+1, changed.Version)
	assert.Equal(t, now, changed.UpdatedAt)
	assert.Equal(t, op.Lease.Renew(now), changed.Lease)
}
