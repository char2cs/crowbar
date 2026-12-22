package reprovisioning_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/operation/call"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/reprovisioning"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type reprovisionRig struct {
	op        *domainoperation.Operation
	readErr   error
	rosterErr error
	retryErr  error
	who       request.Contributors
	asked     []string
	retried   []input.Retry
}

func (r *reprovisionRig) Get(
	_ context.Context,
	_ string,
) (
	*domainoperation.Operation,
	error,
) {
	return r.op, r.readErr
}

func (r *reprovisionRig) Of(
	_ context.Context,
	space string,
	folder string,
) (
	request.Contributors,
	error,
) {
	r.asked = append(r.asked, space+"/"+folder)
	return r.who, r.rosterErr
}

func (r *reprovisionRig) Run(
	_ context.Context,
	in input.Retry,
) (
	agent.Thread,
	error,
) {
	r.retried = append(r.retried, in)
	return agent.Thread{ID: in.Thread}, r.retryErr
}

func TestReprovisionRetry(t *testing.T) {
	failed := failedOperation(t)
	noIntent := *failed
	noIntent.Action = nil
	who := request.Contributors{Owner: gitExt, Declared: []extension.ID{gitExt}}
	tests := []struct {
		name      string
		rig       reprovisionRig
		wantErr   error
		wantAsked []string
		wantRetry []input.Retry
	}{
		{
			name:      "retries with the roster of the stored folder",
			rig:       reprovisionRig{op: failed, who: who},
			wantAsked: []string{spaceID + "/" + gitFolder},
			wantRetry: []input.Retry{{Thread: threadID, Owner: who.Owner, Declared: who.Declared}},
		},
		{name: "an unreadable operation fails", rig: reprovisionRig{readErr: errProvision}, wantErr: errProvision},
		{name: "a thread without an operation is not found", rig: reprovisionRig{}, wantErr: problem.ErrNotFound},
		{name: "an operation without an intent fails", rig: reprovisionRig{op: &noIntent}, wantErr: request.ErrNoIntent},
		{
			name:      "an unreadable roster fails",
			rig:       reprovisionRig{op: failed, rosterErr: errProvision},
			wantErr:   errProvision,
			wantAsked: []string{spaceID + "/" + gitFolder},
		},
		{
			name:      "a failed retry is reported",
			rig:       reprovisionRig{op: failed, retryErr: errProvision},
			wantErr:   errProvision,
			wantAsked: []string{spaceID + "/" + gitFolder},
			wantRetry: []input.Retry{{Thread: threadID}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := tc.rig

			err := reprovisioning.New(&rig, &rig, &rig).Retry(t.Context(), threadID)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.wantAsked, rig.asked)
			assert.Equal(t, tc.wantRetry, rig.retried)
		})
	}
}

const (
	threadID  = "0b0c4f4e-5d1c-4a52-9a52-111111111111"
	spaceID   = "space-1"
	gitFolder = "repo"
	gitExt    = extension.ID("git")
)

var errProvision = errors.New("provision failed")

func failedOperation(
	t *testing.T,
) *domainoperation.Operation {
	t.Helper()
	values, err := json.Marshal(request.Request{Folder: gitFolder})
	require.NoError(t, err)
	return &domainoperation.Operation{
		ID:     threadID,
		Space:  spaceID,
		Action: &call.Action{ID: domainoperation.ThreadCreate.String(), Target: threadID, Values: values},
	}
}
