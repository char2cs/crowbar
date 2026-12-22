package failure_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/failure"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type failRig struct {
	log       []string
	reasons   []string
	causes    []error
	threadErr error
	opErr     error
}

func (r *failRig) Fail(
	_ context.Context,
	id string,
	reason string,
) (
	agent.Thread,
	error,
) {
	r.log = append(r.log, "thread:"+id)
	r.reasons = append(r.reasons, reason)
	return agent.Thread{ID: id}, r.threadErr
}

type failOperations struct {
	rig *failRig
}

func (o failOperations) Fail(
	_ context.Context,
	id string,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	o.rig.log = append(o.rig.log, "operation:"+id)
	o.rig.causes = append(o.rig.causes, cause)
	return domainoperation.Operation{ID: id}, o.rig.opErr
}

type failCase struct {
	name      string
	threadErr error
	opErr     error
	wantLog   []string
	wantErr   error
}

func TestFailRun(t *testing.T) {
	t.Parallel()
	tests := []failCase{
		{name: "the thread and the operation both fail with the cause", wantLog: []string{"thread:" + threadID, "operation:" + threadID}},
		{name: "an operation that already settled is not an error", opErr: problem.ErrConflict, wantLog: []string{"thread:" + threadID, "operation:" + threadID}},
		{name: "a thread that cannot be failed leaves the operation alone", threadErr: errStore, wantLog: []string{"thread:" + threadID}, wantErr: errStore},
		{name: "an operation that cannot be failed is an error", opErr: errStore, wantLog: []string{"thread:" + threadID, "operation:" + threadID}, wantErr: errStore},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c failCase) check(t *testing.T) {
	t.Parallel()
	cause := problem.New(problem.Conflict, "needs approval")
	rig := &failRig{threadErr: c.threadErr, opErr: c.opErr}
	err := failure.New(rig, failOperations{rig: rig}).Run(context.Background(), threadID, cause)
	assert.Equal(t, c.wantLog, rig.log)
	if c.wantErr != nil {
		require.ErrorIs(t, err, c.wantErr)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, []string{"needs approval"}, rig.reasons)
	assert.Equal(t, []error{cause}, rig.causes)
}

const (
	threadID = "0b0c4f4e-5d1c-4a52-9a52-111111111111"
)

var errStore = errors.New("store failed")
