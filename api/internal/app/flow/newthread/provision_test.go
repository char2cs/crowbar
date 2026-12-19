package newthread_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
)

var errProvision = errors.New("provision failed")

type provisionRig struct {
	who       newthread.Contributors
	rosterErr error
	submitErr error
	startErr  error
	outcome   newthread.SubmitOutcome
	submitted []newthread.SubmitInput
	started   []newthread.StartInput
	failed    []error
}

func (r *provisionRig) Of(
	_ context.Context,
	_ string,
	_ string,
) (
	newthread.Contributors,
	error,
) {
	return r.who, r.rosterErr
}

func (r *provisionRig) Run(
	_ context.Context,
	in newthread.SubmitInput,
) (
	newthread.SubmitOutcome,
	error,
) {
	r.submitted = append(r.submitted, in)
	return r.outcome, r.submitErr
}

type provisionStart struct{ rig *provisionRig }

func (s provisionStart) Run(
	_ context.Context,
	in newthread.StartInput,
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
	cause error,
) error {
	f.rig.failed = append(f.rig.failed, cause)
	return nil
}

func (r *provisionRig) flow() *newthread.Provision {
	return newthread.NewProvision(r, r, provisionStart{rig: r}, provisionFailer{rig: r})
}

type provisionCase struct {
	name        string
	rig         provisionRig
	wantErr     error
	wantSubmit  bool
	wantStarted []newthread.StartInput
	wantFailed  int
}

func TestProvisionRun(t *testing.T) {
	who := newthread.Contributors{Owner: gitExt, Declared: []extension.ID{gitExt, "docs"}}
	tests := []provisionCase{
		{
			name:        "submits then starts in the folder the owner returned",
			rig:         provisionRig{who: who, outcome: newthread.SubmitOutcome{Folder: "made"}},
			wantSubmit:  true,
			wantStarted: []newthread.StartInput{{Space: spaceID, Thread: threadID, Folder: "made"}},
		},
		{
			name:       "a failed submit starts nothing",
			rig:        provisionRig{who: who, submitErr: errProvision},
			wantErr:    errProvision,
			wantSubmit: true,
		},
		{
			name:        "a failed start is reported",
			rig:         provisionRig{who: who, startErr: errProvision},
			wantErr:     errProvision,
			wantSubmit:  true,
			wantStarted: []newthread.StartInput{{Space: spaceID, Thread: threadID}},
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
	who newthread.Contributors,
) {
	t.Helper()
	rig := c.rig

	err := rig.flow().Run(t.Context(), request(nil))

	require.ErrorIs(t, err, c.wantErr)
	assert.Equal(t, c.wantStarted, rig.started)
	assert.Len(t, rig.failed, c.wantFailed)
	require.Equal(t, c.wantSubmit, len(rig.submitted) == 1)
	if c.wantSubmit {
		assert.Equal(t, newthread.SubmitInput{Request: request(nil), Owner: who.Owner, Declared: who.Declared, Attempt: 1}, rig.submitted[0])
	}
}
