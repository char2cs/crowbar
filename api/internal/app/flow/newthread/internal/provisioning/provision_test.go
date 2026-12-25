package provisioning_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/provisioning"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/engine/agent"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	errProvision = errors.New("provision failed")
	errRecord    = errors.New("record failed")
)

type provisionRig struct {
	who       request.Contributors
	rosterErr error
	submitErr error
	startErr  error
	failErr   error
	outcome   request.Outcome
	submitted []input.Submission
	started   []input.Launch
	failed    []error
}

func (r *provisionRig) Of(
	_ context.Context,
	_ string,
	_ string,
) (
	request.Contributors,
	error,
) {
	return r.who, r.rosterErr
}

func (r *provisionRig) Run(
	_ context.Context,
	in input.Submission,
) (
	request.Outcome,
	error,
) {
	r.submitted = append(r.submitted, in)
	return r.outcome, r.submitErr
}

type provisionStart struct{ rig *provisionRig }

func (s provisionStart) Run(
	_ context.Context,
	in input.Launch,
) (
	bool,
	error,
) {
	s.rig.started = append(s.rig.started, in)
	return true, s.rig.startErr
}

type provisionFailer struct{ rig *provisionRig }

func (f provisionFailer) Run(
	_ context.Context,
	_ string,
	_ int,
	cause error,
) error {
	f.rig.failed = append(f.rig.failed, cause)
	return f.rig.failErr
}

func (r *provisionRig) flow() provisioning.Provisioner {
	return provisioning.New(r, r, provisionStart{rig: r}, provisionFailer{rig: r})
}

type provisionCase struct {
	name        string
	rig         provisionRig
	wantErr     error
	wantSubmit  bool
	wantStarted []input.Launch
	wantFailed  int
}

func TestProvisionRun(t *testing.T) {
	who := request.Contributors{Owner: gitExt, Declared: []extension.ID{gitExt, "docs"}}
	tests := []provisionCase{
		{
			name:        "submits then starts in the folder the owner returned",
			rig:         provisionRig{who: who, outcome: request.Outcome{Folder: "made"}},
			wantSubmit:  true,
			wantStarted: []input.Launch{{Space: spaceID, Thread: threadID, Folder: "made", Attempt: 1}},
		},
		{
			name:       "a failed submit starts nothing",
			rig:        provisionRig{who: who, submitErr: errProvision},
			wantErr:    errProvision,
			wantSubmit: true,
			wantFailed: 1,
		},
		{
			name:        "a failed start is reported",
			rig:         provisionRig{who: who, startErr: errProvision},
			wantErr:     errProvision,
			wantSubmit:  true,
			wantStarted: []input.Launch{{Space: spaceID, Thread: threadID, Attempt: 1}},
			wantFailed:  1,
		},
		{
			name:       "a failure that cannot be recorded reports both errors",
			rig:        provisionRig{who: who, submitErr: errProvision, failErr: errRecord},
			wantErr:    errRecord,
			wantSubmit: true,
			wantFailed: 1,
		},
		{
			name:       "an unreadable roster fails the thread",
			rig:        provisionRig{rosterErr: errProvision},
			wantErr:    errProvision,
			wantFailed: 1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.check(t, who)
		})
	}
}

func (c provisionCase) check(
	t *testing.T,
	who request.Contributors,
) {
	t.Helper()
	rig := c.rig

	err := rig.flow().Run(t.Context(), createRequest(nil))

	require.ErrorIs(t, err, c.wantErr)
	assert.Equal(t, c.wantStarted, rig.started)
	require.Len(t, rig.failed, c.wantFailed)
	for _, cause := range rig.failed {
		require.ErrorIs(t, err, cause)
		assert.Contains(t, []error{errProvision}, cause)
	}
	require.Equal(t, c.wantSubmit, len(rig.submitted) == 1)
	if c.wantSubmit {
		assert.Equal(t, input.Submission{Request: createRequest(nil), Owner: who.Owner, Declared: who.Declared, Attempt: 1}, rig.submitted[0])
	}
}

const (
	threadID = "0b0c4f4e-5d1c-4a52-9a52-111111111111"
	spaceID  = "space-1"
	userDir  = "notes"
	gitExt   = extension.ID("git")
)

func createRequest(
	mutate func(*request.Request),
) (
	req request.Request,
) {
	req = request.Request{ID: threadID, Space: spaceID, Folder: userDir, Prompt: "hello", Surface: agent.SurfaceChat}
	if mutate != nil {
		mutate(&req)
	}
	return req
}
