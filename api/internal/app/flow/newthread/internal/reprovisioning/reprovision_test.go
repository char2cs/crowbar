package reprovisioning_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"

	"github.com/char2cs/crowbar/api/internal/domain/operation/call"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/reprovisioning"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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
	folder    domainfolder.Folder
	folderErr error
	other     domainfolder.Folder
	unplaced  bool
}

func (r *reprovisionRig) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	held := []domainfolder.Folder{r.folder}
	if r.other.ID != "" {
		held = append(held, r.other)
	}
	placements := map[thread.ID]domainfolder.Placement{threadID: {}}
	if r.unplaced {
		placements = nil
	}
	return folder.Snapshot{Tree: tree.Load(spaceID, held, placements)}, r.folderErr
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
	at string,
) (
	request.Contributors,
	error,
) {
	r.asked = append(r.asked, space+"/"+at)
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

			err := reprovisioning.New(&rig, &rig, &rig, &rig).Retry(t.Context(), threadID)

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

func TestReprovisionRecovered(t *testing.T) {
	setup := request.SetupItem(domainoperation.Failed)
	changed := event.Fact{Name: event.FolderChanged, Space: spaceID, Target: "wt"}
	tests := []struct {
		name string
		rig  reprovisionRig
		fact event.Fact
		want bool
	}{
		{"a ready folder after its setup failed", reprovisionRig{folder: ownedFolder(domainfolder.Ready()), op: threadOp(domainoperation.Failed, setup)}, changed, true},
		{"a second change while the retry runs", reprovisionRig{folder: ownedFolder(domainfolder.Ready()), op: threadOp(domainoperation.Running, setup)}, changed, false},
		{"a change after the retry succeeded", reprovisionRig{folder: ownedFolder(domainfolder.Ready()), op: threadOp(domainoperation.Succeeded, setup)}, changed, false},
		{"a failure that was not the folder", reprovisionRig{folder: ownedFolder(domainfolder.Ready()), op: threadOp(domainoperation.Failed)}, changed, false},
		{"a folder still failed", reprovisionRig{folder: ownedFolder(domainfolder.Failed("held")), op: threadOp(domainoperation.Failed, setup)}, changed, false},
		{"another folder of the thread still failed", reprovisionRig{folder: ownedFolder(domainfolder.Ready()), other: staleFolder(), op: threadOp(domainoperation.Failed, setup)}, changed, false},
		{"a folder of no thread", reprovisionRig{folder: domainfolder.Folder{ID: "wt", State: domainfolder.Ready()}}, changed, false},
		{"a thread without an operation", reprovisionRig{folder: ownedFolder(domainfolder.Ready())}, changed, false},
		{"another fact", reprovisionRig{folder: ownedFolder(domainfolder.Ready()), op: threadOp(domainoperation.Failed, setup)}, event.Fact{Name: event.FolderCreated}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := tc.rig

			subject, recovered, err := reprovisioning.New(&rig, &rig, &rig, &rig).Recovered(t.Context(), tc.fact)

			require.NoError(t, err)
			assert.Equal(t, tc.want, recovered)
			assert.Equal(t, tc.want, subject == thread.ID(threadID) && recovered)
		})
	}
}

func TestReprovisionRecoveredAfterAFolderIsRemoved(
	t *testing.T,
) {
	setup := request.SetupItem(domainoperation.Failed)
	failed := threadOp(domainoperation.Failed, setup)
	removed := event.Fact{Name: event.FolderDeleted, Space: spaceID, Target: "old", Payload: json.RawMessage(`{"forThread":"` + threadID + `"}`)}
	tests := []struct {
		name string
		rig  reprovisionRig
		want bool
	}{
		{"the last failed folder beside a ready one", reprovisionRig{folder: ownedFolder(domainfolder.Ready()), op: failed}, true},
		{"another folder still failed", reprovisionRig{folder: ownedFolder(domainfolder.Failed("held")), op: failed}, false},
		{"no folder left for the thread", reprovisionRig{folder: domainfolder.Folder{ID: "wt"}, op: failed}, false},
		{"the thread is deleted", reprovisionRig{folder: ownedFolder(domainfolder.Ready()), op: failed, unplaced: true}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := tc.rig

			_, recovered, err := reprovisioning.New(&rig, &rig, &rig, &rig).Recovered(t.Context(), removed)

			require.NoError(t, err)
			assert.Equal(t, tc.want, recovered)
		})
	}
}

func ownedFolder(
	state domainfolder.State,
) domainfolder.Folder {
	return domainfolder.Restore(domainfolder.Folder{ID: "wt", State: state}, domainfolder.ExtensionOwner(gitExt), threadID)
}

func threadOp(
	state domainoperation.State,
	items ...domainoperation.Item,
) *domainoperation.Operation {
	return &domainoperation.Operation{ID: threadID, State: state, Items: items}
}

func staleFolder() domainfolder.Folder {
	held := domainfolder.Folder{ID: "old", State: domainfolder.Failed("held")}
	return domainfolder.Restore(held, domainfolder.ExtensionOwner(gitExt), threadID)
}
