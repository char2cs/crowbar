package retrial_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/retrial"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/retrial/port"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func withThread(
	held domainfolder.Folder,
	thread domainthread.ID,
) domainfolder.Folder {
	return domainfolder.Restore(held, held.Owner(), thread)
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

type retryFake struct {
	held      []domainoperation.Operation
	tree      tree.Tree
	treeErr   error
	listErr   error
	beginErr  error
	runErr    error
	finishErr error
	failErr   error
	runs      []owned.Task
	finished  []string
	failed    map[string]error
	threads   []domainthread.ID
	threadErr error
}

type retryThreads struct{ fake *retryFake }

func (r retryThreads) Retry(
	_ context.Context,
	id domainthread.ID,
) error {
	r.fake.threads = append(r.fake.threads, id)
	return r.fake.threadErr
}

func (f *retryFake) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: f.tree}, f.treeErr
}

func (f *retryFake) Snapshot(
	context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return f.held, f.listErr
}

func (f *retryFake) BeginAttempt(
	_ context.Context,
	id string,
) (
	idempotency.Key,
	error,
) {
	return idempotency.AttemptKey(id, 2), f.beginErr
}

func (f *retryFake) Finish(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.finished = append(f.finished, id)
	return domainoperation.Operation{ID: id}, f.finishErr
}

func (f *retryFake) Fail(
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
	return domainoperation.Operation{ID: id}, f.failErr
}

func (f *retryFake) Run(
	_ context.Context,
	run owned.Task,
) error {
	f.runs = append(f.runs, run)
	return f.runErr
}

func (f *retryFake) retry() retrial.Retry {
	return retrial.New(f, f, f, f, f, retryThreads{fake: f})
}

func failedTree(
	t *testing.T,
) tree.Tree {
	t.Helper()
	return treeOf(withThread(ownedFolder(t, "wt", "/work/wt", domainfolder.Failed("timed out")), "t1"))
}

func attemptOf(
	id string,
	state domainoperation.State,
	age time.Duration,
) domainoperation.Operation {
	return domainoperation.Operation{
		ID:         id,
		Kind:       "git.merge",
		Folder:     "wt",
		State:      state,
		Origin:     event.UserOrigin(),
		RetryState: []byte(`{"branch":"b"}`),
		UpdatedAt:  time.Unix(0, 0).Add(age),
	}
}

func TestRetryRefusals(t *testing.T) {
	removal := attemptOf("rm", domainoperation.Failed, time.Hour)
	removal.Action = &call.Action{ID: "git.discard-done", Target: "wt"}
	ready := treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready()))
	tests := []struct {
		name string
		tree func(t *testing.T) tree.Tree
		held []domainoperation.Operation
		want error
	}{
		{name: "a ready folder", tree: func(*testing.T) tree.Tree { return ready }, want: retrial.ErrRetryNotFailed},
		{name: "a missing folder", tree: func(*testing.T) tree.Tree { return treeOf() }, want: problem.ErrNotFound},
		{name: "a failed removal", tree: failedTree, held: []domainoperation.Operation{removal}, want: retrial.ErrRetryRemoval},
		{name: "a cancelled setup", tree: failedTree, held: []domainoperation.Operation{attemptOf("c", domainoperation.Cancelled, 0)}, want: retrial.ErrRetryCancelled},
		{name: "an attempt still running", tree: failedTree, held: []domainoperation.Operation{attemptOf("r", domainoperation.Running, 0)}, want: retrial.ErrRetryRunning},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &retryFake{tree: tc.tree(t), held: tc.held}

			err := fake.retry().Run(t.Context(), spaceID, "wt")

			require.ErrorIs(t, err, tc.want)
			assert.Empty(t, fake.runs)
		})
	}
}

func TestRetryOfAThreadsFolderRetriesTheThread(t *testing.T) {
	tests := []struct {
		name    string
		thread  domainthread.ID
		state   domainoperation.State
		threads []domainthread.ID
		runs    int
	}{
		{"its own failed create", "t1", domainoperation.Failed, []domainthread.ID{"t1"}, 0},
		{"its own lapsed create", "t1", domainoperation.Lapsed, []domainthread.ID{"t1"}, 0},
		{"its own create still running", "t1", domainoperation.Running, []domainthread.ID{"t1"}, 0},
		{"a thread only started inside it", "t2", domainoperation.Failed, nil, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			create := attemptOf(tc.thread.String(), tc.state, 0)
			create.Kind = domainoperation.ThreadCreate
			create.Thread = tc.thread
			fake := &retryFake{tree: failedTree(t), held: []domainoperation.Operation{create}}

			require.NoError(t, fake.retry().Run(t.Context(), spaceID, "wt"))

			assert.Equal(t, tc.threads, fake.threads)
			assert.Len(t, fake.runs, tc.runs)
		})
	}
}

func TestRetryReportsAThreadThatCannotBeRetried(t *testing.T) {
	create := attemptOf("t1", domainoperation.Failed, 0)
	create.Kind = domainoperation.ThreadCreate
	create.Thread = "t1"
	fake := &retryFake{tree: failedTree(t), held: []domainoperation.Operation{create}, threadErr: problem.ErrConflict}

	err := fake.retry().Run(t.Context(), spaceID, "wt")

	require.ErrorIs(t, err, problem.ErrConflict)
}

func TestRetryRunsTheDeclaredActionWithTheSavedState(t *testing.T) {
	older := attemptOf("old", domainoperation.Lapsed, 0)
	older.RetryState = []byte(`{"branch":"old"}`)
	fake := &retryFake{
		tree: failedTree(t),
		held: []domainoperation.Operation{older, attemptOf("new", domainoperation.Lapsed, time.Hour)},
	}

	require.NoError(t, fake.retry().Run(t.Context(), spaceID, "wt"))

	require.Len(t, fake.runs, 1)
	assert.Equal(t, "wt", fake.runs[0].Folder.ID)
	assert.Equal(t, idempotency.AttemptKey("new", 2), fake.runs[0].Key)
	assert.JSONEq(t, `{"branch":"b"}`, string(fake.runs[0].State))
	assert.Equal(t, event.UserOrigin(), fake.runs[0].Origin)
	assert.Equal(t, []string{"new"}, fake.finished)
}

func TestRetryWithoutAFailingOperationRunsWithUserOrigin(t *testing.T) {
	succeeded := attemptOf("done", domainoperation.Succeeded, 0)
	other := attemptOf("other", domainoperation.Lapsed, 0)
	other.Folder = "elsewhere"
	fake := &retryFake{tree: failedTree(t), held: []domainoperation.Operation{succeeded, other}}

	require.NoError(t, fake.retry().Run(t.Context(), spaceID, "wt"))

	require.Len(t, fake.runs, 1)
	assert.Equal(t, event.UserOrigin(), fake.runs[0].Origin)
	assert.Empty(t, fake.runs[0].Key)
	assert.Empty(t, fake.runs[0].State)
	assert.Empty(t, fake.finished)
}

func TestRetryRecordsAFailedAttempt(t *testing.T) {
	boom := errors.New("boom")
	fake := &retryFake{
		tree:   failedTree(t),
		held:   []domainoperation.Operation{attemptOf("op", domainoperation.Lapsed, 0)},
		runErr: boom,
	}

	err := fake.retry().Run(t.Context(), spaceID, "wt")

	require.ErrorIs(t, err, boom)
	assert.Equal(t, map[string]error{"op": boom}, fake.failed)
	assert.Empty(t, fake.finished)
}

func TestRetryReportsFailures(t *testing.T) {
	boom := errors.New("boom")
	lapsed := []domainoperation.Operation{attemptOf("op", domainoperation.Lapsed, 0)}
	failed := failedTree(t)
	mine, err := domainfolder.New("wt", spaceID, domainfolder.UserOwner(), "")
	require.NoError(t, err)
	mine.State = domainfolder.Failed("x")
	tests := []struct {
		name  string
		setup func(f *retryFake)
	}{
		{name: "reading the tree", setup: func(f *retryFake) { f.treeErr = boom }},
		{name: "listing operations", setup: func(f *retryFake) { f.tree, f.listErr = failed, boom }},
		{name: "beginning the attempt", setup: func(f *retryFake) { f.tree, f.held, f.beginErr = failed, lapsed, boom }},
		{name: "finishing", setup: func(f *retryFake) { f.tree, f.held, f.finishErr = failed, lapsed, boom }},
		{name: "a user folder", setup: func(f *retryFake) { f.tree = treeOf(mine) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &retryFake{}
			tc.setup(fake)

			assert.Error(t, fake.retry().Run(t.Context(), spaceID, "wt"))
		})
	}
}

type gatedRetry struct {
	port.RetryRunner
	entered chan struct{}
	release chan struct{}
	active  atomic.Int32
	overlap atomic.Bool
}

func (g *gatedRetry) Run(
	ctx context.Context,
	run owned.Task,
) error {
	if g.active.Add(1) > 1 {
		g.overlap.Store(true)
	}
	defer g.active.Add(-1)
	g.entered <- struct{}{}
	<-g.release
	return g.RetryRunner.Run(ctx, run)
}

func TestRetryRunsOneAttemptAtATime(t *testing.T) {
	fake := &retryFake{
		tree: failedTree(t),
		held: []domainoperation.Operation{attemptOf("new", domainoperation.Lapsed, time.Hour)},
	}
	gate := &gatedRetry{RetryRunner: fake, entered: make(chan struct{}, 2), release: make(chan struct{})}
	retry := retrial.New(fake, fake, fake, fake, gate, retryThreads{fake: fake})
	var group sync.WaitGroup
	group.Go(func() { assert.NoError(t, retry.Run(t.Context(), spaceID, "wt")) })
	<-gate.entered
	group.Go(func() { assert.NoError(t, retry.Run(t.Context(), spaceID, "wt")) })
	close(gate.release)
	group.Wait()

	assert.False(t, gate.overlap.Load())
	assert.Len(t, fake.runs, 2)
}

func TestRetryReportsWhatTheAttemptDiedOfWhenTheOperationAlreadyEnded(t *testing.T) {
	trap := errors.New("action crashed: unreachable")
	ended := fmt.Errorf("repository/operation: stale: %w", problem.ErrConflict)
	tests := []struct {
		name      string
		runErr    error
		settleErr error
		want      error
	}{
		{name: "a trapped attempt reports the trap", runErr: trap, settleErr: ended, want: trap},
		{name: "a finished attempt is settled", settleErr: ended},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &retryFake{
				tree:      failedTree(t),
				held:      []domainoperation.Operation{attemptOf("op", domainoperation.Lapsed, 0)},
				runErr:    tt.runErr,
				failErr:   tt.settleErr,
				finishErr: tt.settleErr,
			}

			err := fake.retry().Run(t.Context(), spaceID, "wt")

			require.ErrorIs(t, err, tt.want)
			require.NotErrorIs(t, err, problem.ErrConflict)
		})
	}
}
