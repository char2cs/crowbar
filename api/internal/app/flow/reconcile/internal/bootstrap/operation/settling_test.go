package operation_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestBootOperationsLogsACreateItCloses(t *testing.T) {
	const closed = "reconcile: closed an operation that can no longer be carried out"
	logged := testutil.CaptureLog(t, testutil.Message(closed))
	refusal := problem.New(problem.NotFound, "no such folder")
	fake := &bootOpFake{unfinished: []domainoperation.Operation{createOperation("t1")}, createErr: refusal}

	require.NoError(t, settleBoot(t, fake))

	assert.Len(t, logged, 1)
}

func TestBootOperationsReportsAnOperationItCannotClose(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		deleted bool
		threads map[string]agent.Thread
		refused error
	}{
		{name: "a cancel", deleted: true},
		{name: "a finish", threads: map[string]agent.Thread{"t1": {ID: "t1", State: "ready"}}},
		{name: "a rejection", refused: problem.ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &bootOpFake{
				unfinished: []domainoperation.Operation{createOperation("t1")},
				deleted:    map[string]bool{"t1": tc.deleted},
				createErr:  tc.refused,
				threads:    tc.threads,
				settleErr:  boom,
			}

			require.ErrorIs(t, settleBoot(t, fake), boom)
		})
	}
}
