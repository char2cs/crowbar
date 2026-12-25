package failure_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/failure"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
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
	items     []domainoperation.Item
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
	err := failure.New(rig, failOperations{rig: rig}, setupFolders{}, failOperations{rig: rig}, everyAttempt{}).Run(context.Background(), threadID, 1, cause)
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

type setupFolders struct {
	state domainfolder.State
	owned bool
}

func (f setupFolders) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	if !f.owned {
		return folder.Snapshot{Tree: tree.Load("", nil, nil)}, nil
	}
	held := domainfolder.Restore(domainfolder.Folder{ID: "wt", State: f.state}, domainfolder.ExtensionOwner("git"), threadID)
	return folder.Snapshot{Tree: tree.Load("", []domainfolder.Folder{held}, nil)}, nil
}

func (o failOperations) Progress(
	_ context.Context,
	id string,
	item domainoperation.Item,
) (
	domainoperation.Operation,
	error,
) {
	o.rig.items = append(o.rig.items, item)
	return domainoperation.Operation{ID: id}, nil
}

func TestFailRunNotesWhetherTheThreadsOwnFolderSetupFailed(t *testing.T) {
	tests := []struct {
		name    string
		folders setupFolders
		want    []domainoperation.State
	}{
		{"its folder failed", setupFolders{state: domainfolder.Failed("held"), owned: true}, []domainoperation.State{domainoperation.Failed}},
		{"its folder is ready", setupFolders{state: domainfolder.Ready(), owned: true}, []domainoperation.State{domainoperation.Succeeded}},
		{"it has no folder", setupFolders{}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := &failRig{}

			err := failure.New(rig, failOperations{rig: rig}, tc.folders, failOperations{rig: rig}, everyAttempt{}).Run(t.Context(), threadID, 1, errStore)

			require.NoError(t, err)
			assert.Equal(t, tc.want, statesOf(rig.items))
		})
	}
}

func statesOf(
	items []domainoperation.Item,
) (
	states []domainoperation.State,
) {
	for _, item := range items {
		states = append(states, item.State)
	}
	return states
}

type everyAttempt struct{}

func (everyAttempt) During(
	_ context.Context,
	_ string,
	_ int,
	act func() error,
) error {
	return act()
}
