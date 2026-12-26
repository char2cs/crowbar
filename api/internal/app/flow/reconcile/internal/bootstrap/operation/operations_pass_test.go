package operation_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/operation"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func storedOperation(
	state domainoperation.State,
	folderID string,
) domainoperation.Operation {
	return domainoperation.Operation{
		ID:            "rm",
		Kind:          "repo.delete",
		Space:         spaceID,
		Folder:        folderID,
		State:         state,
		Origin:        event.UserOrigin(),
		Action:        &call.Action{ID: "git.discard-done", Target: folderID},
		Consent:       consent.DiscardWorkAtRisk,
		ResumeConsent: consent.KeepWorkAtRisk,
	}
}

const (
	spaceID  = "s1"
	gitOwner = "git"
)

func ownedFolder(
	t *testing.T,
	id string,
	path string,
	state domainfolder.State,
) domainfolder.Folder {
	t.Helper()
	owner := domainfolder.ExtensionOwner(extension.ID(gitOwner))
	made, err := domainfolder.New(id, spaceID, owner, id+"-key")
	require.NoError(t, err)
	made.Path = path
	made.State = state
	made.Rev = 3
	return made
}

func treeOf(
	folders ...domainfolder.Folder,
) tree.Tree {
	return tree.Load(spaceID, folders, nil)
}

type bootOpFake struct {
	unfinished []domainoperation.Operation
	finals     map[string]domainoperation.Operation
	deleted    map[string]bool
	threads    map[string]agent.Thread
	tree       tree.Tree
	standing   extension.BootOpStanding

	listErr     error
	getOpErr    error
	beginErr    error
	settleErr   error
	deletedErr  error
	threadErr   error
	createErr   error
	failThrdErr error
	treeErr     error
	standingErr error
	resumeErr   error
	recoverErr  error

	steps      []string
	begun      []string
	cancelled  []string
	finished   []string
	failed     map[string]error
	created    []agent.ThreadSpec
	failedThrd map[string]string
}

func (f *bootOpFake) Unfinished(
	context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return f.unfinished, f.listErr
}

func (f *bootOpFake) Get(
	_ context.Context,
	id string,
) (
	*domainoperation.Operation,
	error,
) {
	final, found := f.finals[id]
	if !found {
		return nil, f.getOpErr
	}
	return &final, f.getOpErr
}

func (f *bootOpFake) BeginAttempt(
	_ context.Context,
	id string,
) (
	idempotency.Key,
	error,
) {
	f.begun = append(f.begun, id)
	return idempotency.AttemptKey(id, len(f.begun)), f.beginErr
}

func (f *bootOpFake) Finish(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.finished = append(f.finished, id)
	return domainoperation.Operation{ID: id}, f.settleErr
}

func (f *bootOpFake) Fail(
	_ context.Context,
	id string,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	if f.failed == nil {
		f.failed = map[string]error{}
	}
	f.failed[id] = cause
	return domainoperation.Operation{ID: id}, f.settleErr
}

func (f *bootOpFake) Cancel(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.cancelled = append(f.cancelled, id)
	return domainoperation.Operation{ID: id}, f.settleErr
}

func (f *bootOpFake) Deleted(
	_ context.Context,
	id string,
) (
	bool,
	error,
) {
	return f.deleted[id], f.deletedErr
}

func (f *bootOpFake) threadGet(
	id string,
) (
	agent.Thread,
	error,
) {
	if f.threadErr != nil {
		return agent.Thread{}, f.threadErr
	}
	held, found := f.threads[id]
	if !found {
		return agent.Thread{}, problem.ErrNotFound
	}
	return held, nil
}

func (f *bootOpFake) Create(
	_ context.Context,
	spec agent.ThreadSpec,
) (
	agent.Thread,
	error,
) {
	f.created = append(f.created, spec)
	return agent.Thread{ID: spec.ID}, f.createErr
}

func (f *bootOpFake) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: f.tree}, f.treeErr
}

func (f *bootOpFake) Standing(
	context.Context,
	extension.ID,
) (
	extension.BootOpStanding,
	error,
) {
	return f.standing, f.standingErr
}

func (f *bootOpFake) Resume(
	context.Context,
) error {
	f.steps = append(f.steps, "resume")
	return f.resumeErr
}

func (f *bootOpFake) Run(
	context.Context,
) error {
	f.steps = append(f.steps, "recover")
	return f.recoverErr
}

type bootOpThreads struct{ fake *bootOpFake }

func (b bootOpThreads) Get(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	return b.fake.threadGet(id)
}

func (b bootOpThreads) Create(
	ctx context.Context,
	spec agent.ThreadSpec,
) (
	agent.Thread,
	error,
) {
	return b.fake.Create(ctx, spec)
}

func (b bootOpThreads) Fail(
	_ context.Context,
	id string,
	reason string,
) (
	agent.Thread,
	error,
) {
	if b.fake.failedThrd == nil {
		b.fake.failedThrd = map[string]string{}
	}
	b.fake.failedThrd[id] = reason
	return agent.Thread{ID: id}, b.fake.failThrdErr
}

func (f *bootOpFake) boot() operation.BootOperations {
	return operation.New(f, f, f, f, f, bootOpThreads{fake: f}, bootOpThreads{fake: f}, f, f, f, f)
}

func createOperation(
	id string,
) domainoperation.Operation {
	return domainoperation.Operation{
		ID:     id,
		Kind:   domainoperation.ThreadCreate,
		Space:  spaceID,
		Folder: "wt",
		Thread: thread.ID(id),
		State:  domainoperation.Lapsed,
		Action: &call.Action{
			ID:     domainoperation.ThreadCreate.String(),
			Target: id,
			Values: []byte(`{"folder":"wt","parentThreadId":"p1","prompt":"hi","provider":"claude","surface":"chat"}`),
		},
	}
}

func innerOperation(
	id string,
	folderID string,
) domainoperation.Operation {
	return domainoperation.Operation{
		ID:     id,
		Kind:   "git.worktree-add",
		Space:  spaceID,
		Folder: folderID,
		State:  domainoperation.Lapsed,
	}
}

func TestBootOperationsCancelsOperationsOfDeletedThreads(t *testing.T) {
	owner := innerOperation("add", "wt")
	owner.Thread = "t1"
	fake := &bootOpFake{
		unfinished: []domainoperation.Operation{createOperation("t1"), owner, createOperation("t2")},
		deleted:    map[string]bool{"t1": true},
		threads:    map[string]agent.Thread{"t2": {ID: "t2", State: "pending"}},
		tree:       treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())),
	}

	require.NoError(t, settleBoot(t, fake))

	assert.Equal(t, []string{"t1", "add"}, fake.cancelled)
	assert.Equal(t, []string{"t1", "add"}, fake.begun)
	assert.Empty(t, fake.created)
	assert.Empty(t, fake.failedThrd)
}

func TestBootOperationsSettlesThreadCreates(t *testing.T) {
	tests := []struct {
		name        string
		threads     map[string]agent.Thread
		wantCreated []agent.ThreadSpec
		wantFailed  map[string]string
	}{
		{
			name:    "a thread that exists is left to the agent recovery",
			threads: map[string]agent.Thread{"t1": {ID: "t1", State: "pending"}},
		},
		{
			name: "a missing thread is created from the intent as failed with Retry kept",
			wantCreated: []agent.ThreadSpec{{
				ID: "t1", SpaceID: spaceID, Folder: "wt", ParentThread: "p1", Prompt: "hi", ProviderID: "claude", Surface: "chat",
			}},
			wantFailed: map[string]string{"t1": "Crowbar restarted"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &bootOpFake{unfinished: []domainoperation.Operation{createOperation("t1")}, threads: tc.threads}

			require.NoError(t, settleBoot(t, fake))

			assert.Equal(t, tc.wantCreated, fake.created)
			assert.Equal(t, tc.wantFailed, fake.failedThrd)
			assert.Empty(t, fake.begun)
			assert.Equal(t, []string{"recover"}, fake.steps)
		})
	}
}

func TestBootOperationsResumesConfirmedDeletes(t *testing.T) {
	owned := ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())
	user, err := domainfolder.New("mine", spaceID, domainfolder.UserOwner(), "")
	require.NoError(t, err)
	tests := []struct {
		name       string
		folder     string
		tree       tree.Tree
		standing   extension.BootOpStanding
		wantFailed map[string]string
	}{
		{
			name:   "an owner that is on and approved is resumed",
			folder: "wt", tree: treeOf(owned),
			standing: extension.BootOpStanding{Name: "Git", On: true, Approved: true},
		},
		{
			name:   "an owner that is off ends the delete",
			folder: "wt", tree: treeOf(owned),
			standing:   extension.BootOpStanding{Name: "Git", Approved: true},
			wantFailed: map[string]string{"rm": "Git is off"},
		},
		{
			name:   "a missing grant ends the delete",
			folder: "wt", tree: treeOf(owned),
			standing:   extension.BootOpStanding{Name: "Git", On: true},
			wantFailed: map[string]string{"rm": "Git needs approval in Settings › Extensions"},
		},
		{
			name: "a Space delete has no owner to check", folder: "", tree: treeOf(owned),
			standing: extension.BootOpStanding{Name: "Git"},
		},
		{
			name: "a user folder has no owner to check", folder: "mine", tree: treeOf(user),
			standing: extension.BootOpStanding{Name: "Git"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &bootOpFake{
				unfinished: []domainoperation.Operation{storedOperation(domainoperation.Lapsed, tc.folder)},
				tree:       tc.tree,
				standing:   tc.standing,
			}

			require.NoError(t, settleBoot(t, fake))

			assert.Equal(t, orEmpty(tc.wantFailed), fake.reasons())
			assert.Equal(t, []string{"resume", "recover"}, fake.steps)
		})
	}
}

func (f *bootOpFake) reasons() (
	got map[string]string,
) {
	got = map[string]string{}
	for id, cause := range f.failed {
		got[id] = problem.Of(cause).Message
	}
	return got
}

func orEmpty(
	in map[string]string,
) map[string]string {
	if in == nil {
		return map[string]string{}
	}
	return in
}

func assertInner(
	t *testing.T,
	fake *bootOpFake,
	want *problem.Problem,
) {
	t.Helper()
	if want == nil {
		return
	}
	assert.Equal(t, *want, problem.Of(fake.failed["inner"]))
}

func TestBootOperationsSettlesInnerOperationsWithTheResume(t *testing.T) {
	failure := problem.Problem{Code: problem.Conflict, Message: "work at risk"}
	unapproved := problem.Problem{Code: problem.NeedsApproval, Message: "Git needs approval in Settings › Extensions", Extension: "git"}
	tests := []struct {
		name         string
		standing     extension.BootOpStanding
		final        domainoperation.Operation
		wantFinished []string
		wantCancel   []string
		wantFailed   map[string]string
		wantInner    *problem.Problem
	}{
		{
			name:       "a delete refused for approval hands on the whole problem",
			standing:   extension.BootOpStanding{On: true, Approved: true},
			final:      domainoperation.Operation{ID: "rm", State: domainoperation.Failed, Error: &unapproved},
			wantFailed: map[string]string{"inner": unapproved.Message},
			wantInner:  &unapproved,
		},
		{
			name:         "a finished delete finishes the operation started inside it",
			standing:     extension.BootOpStanding{On: true, Approved: true},
			final:        domainoperation.Operation{ID: "rm", State: domainoperation.Succeeded},
			wantFinished: []string{"inner"},
		},
		{
			name:       "a refused delete fails it with the same reason",
			standing:   extension.BootOpStanding{On: true, Approved: true},
			final:      domainoperation.Operation{ID: "rm", State: domainoperation.Failed, Error: &failure},
			wantFailed: map[string]string{"inner": "work at risk"},
		},
		{
			name:       "a cancelled delete cancels it",
			standing:   extension.BootOpStanding{On: true, Approved: true},
			final:      domainoperation.Operation{ID: "rm", State: domainoperation.Cancelled},
			wantCancel: []string{"inner"},
		},
		{
			name:       "a failure without a reason falls back to the restart",
			standing:   extension.BootOpStanding{On: true, Approved: true},
			final:      domainoperation.Operation{ID: "rm", State: domainoperation.Failed},
			wantFailed: map[string]string{"inner": "Crowbar restarted"},
		},
		{
			name:       "a delete that stayed lapsed leaves it for the next boot",
			standing:   extension.BootOpStanding{On: true, Approved: true},
			final:      domainoperation.Operation{ID: "rm", State: domainoperation.Lapsed},
			wantFailed: map[string]string{},
		},
		{
			name:       "an owner that is off ends both",
			standing:   extension.BootOpStanding{Name: "Git", Approved: true},
			wantFailed: map[string]string{"rm": "Git is off", "inner": "Git is off"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &bootOpFake{
				unfinished: []domainoperation.Operation{
					storedOperation(domainoperation.Lapsed, "wt"),
					innerOperation("inner", "wt"),
					innerOperation("other", "elsewhere"),
				},
				finals:   map[string]domainoperation.Operation{"rm": tc.final},
				tree:     treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready()), ownedFolder(t, "elsewhere", "/work/e", domainfolder.Ready())),
				standing: tc.standing,
			}

			require.NoError(t, settleBoot(t, fake))

			assert.Equal(t, orEmpty(tc.wantFailed), fake.reasons())
			assert.Equal(t, tc.wantFinished, fake.finished)
			assert.Equal(t, tc.wantCancel, fake.cancelled)
			assertInner(t, fake, tc.wantInner)
		})
	}
}

func TestBootOperationsLeavesEveryOtherOperationEndedByTheRestart(t *testing.T) {
	fake := &bootOpFake{
		unfinished: []domainoperation.Operation{innerOperation("clone", "wt")},
		tree:       treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())),
	}

	require.NoError(t, settleBoot(t, fake))

	assert.Empty(t, fake.begun)
	assert.Empty(t, fake.failed)
	assert.Equal(t, []string{"recover"}, fake.steps)
}

func TestBootOperationsReportsFailures(t *testing.T) {
	boom := errors.New("boom")
	removal := []domainoperation.Operation{storedOperation(domainoperation.Lapsed, "wt")}
	owned := treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready()))
	on := extension.BootOpStanding{On: true, Approved: true}
	broken := createOperation("t1")
	broken.Action = nil
	badJSON := createOperation("t1")
	badJSON.Action.Values = []byte(`{`)
	tests := []struct {
		name  string
		setup func(f *bootOpFake)
	}{
		{name: "listing operations", setup: func(f *bootOpFake) { f.listErr = boom }},
		{name: "reading a thread's deletion", setup: func(f *bootOpFake) {
			f.unfinished, f.deletedErr = []domainoperation.Operation{createOperation("t1")}, boom
		}},
		{name: "beginning a cancel", setup: func(f *bootOpFake) {
			f.unfinished, f.deleted, f.beginErr = []domainoperation.Operation{createOperation("t1")}, map[string]bool{"t1": true}, boom
		}},
		{name: "reading a thread", setup: func(f *bootOpFake) {
			f.unfinished, f.threadErr = []domainoperation.Operation{createOperation("t1")}, boom
		}},
		{name: "an operation without an intent", setup: func(f *bootOpFake) { f.unfinished = []domainoperation.Operation{broken} }},
		{name: "an unreadable intent", setup: func(f *bootOpFake) { f.unfinished = []domainoperation.Operation{badJSON} }},
		{name: "creating a thread", setup: func(f *bootOpFake) {
			f.unfinished, f.createErr = []domainoperation.Operation{createOperation("t1")}, boom
		}},
		{name: "failing a thread", setup: func(f *bootOpFake) {
			f.unfinished, f.failThrdErr = []domainoperation.Operation{createOperation("t1")}, boom
		}},
		{name: "reading the tree", setup: func(f *bootOpFake) { f.unfinished, f.treeErr = removal, boom }},
		{name: "reading the owner", setup: func(f *bootOpFake) {
			f.unfinished, f.tree, f.standingErr = removal, owned, boom
		}},
		{name: "ending a refused delete", setup: func(f *bootOpFake) {
			f.unfinished, f.tree, f.settleErr = removal, owned, boom
		}},
		{name: "resuming", setup: func(f *bootOpFake) {
			f.unfinished, f.tree, f.standing, f.resumeErr = removal, owned, on, boom
		}},
		{name: "reading a resumed delete", setup: func(f *bootOpFake) {
			f.unfinished, f.tree, f.standing, f.getOpErr = removal, owned, on, boom
			f.finals = map[string]domainoperation.Operation{"rm": {}}
		}},
		{name: "recovering", setup: func(f *bootOpFake) { f.recoverErr = boom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &bootOpFake{}
			tc.setup(fake)

			assert.Error(t, settleBoot(t, fake))
		})
	}
}

func settleBoot(
	t *testing.T,
	fake *bootOpFake,
) error {
	t.Helper()
	boot := fake.boot()
	return errors.Join(boot.Run(t.Context()), boot.Resume(t.Context()))
}

func TestBootOperationsFinishesTheCreateOfAStartedThread(t *testing.T) {
	tests := []struct {
		name         string
		state        domainoperation.State
		thread       string
		wantFinished []string
	}{
		{name: "lapsed by the restart", state: domainoperation.Lapsed, thread: "ready", wantFinished: []string{"t1"}},
		{name: "still running", state: domainoperation.Running, thread: "ready", wantFinished: []string{"t1"}},
		{name: "already failed keeps its failure", state: domainoperation.Failed, thread: "ready"},
		{name: "a pending thread is left", state: domainoperation.Lapsed, thread: "pending"},
		{name: "a failed thread keeps Retry", state: domainoperation.Lapsed, thread: "failed"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			create := createOperation("t1")
			create.State = tc.state
			fake := &bootOpFake{
				unfinished: []domainoperation.Operation{create},
				threads:    map[string]agent.Thread{"t1": {ID: "t1", State: tc.thread}},
			}

			require.NoError(t, settleBoot(t, fake))

			assert.Equal(t, tc.wantFinished, fake.finished)
			assert.Equal(t, tc.wantFinished, fake.begun)
		})
	}
}
