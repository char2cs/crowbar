package newthread_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/pull"
	"github.com/char2cs/crowbar/api/internal/domain/extension/submit"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type heldThreads struct{}

func (heldThreads) Get(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	return agent.Thread{ID: id, State: "ready"}, nil
}

func TestNew(t *testing.T) {
	flows := newthread.New(newthread.Deps{Reader: heldThreads{}})

	got, err := flows.Create.Create(t.Context(), newthread.CreateRequest{ID: "thread-1"})

	require.NoError(t, err)
	assert.Equal(t, "ready", got.State)
	assert.NotNil(t, flows.Start)
	assert.NotNil(t, flows.Fail)
	assert.NotNil(t, flows.Provision)
	assert.NotNil(t, flows.Reprovision)
}

const (
	spaceID    = "space-1"
	repoFolder = "repo-folder"
	madeFolder = "made-folder"
	madeKey    = "made-key"
	threadID   = "0b0c4f4e-5d1c-4a52-9a52-111111111111"
	gitExt     = extension.ID("git")
	refusal    = "Git needs approval in Settings › Extensions"
)

type scenarioThreads struct {
	held        agent.Thread
	unstartable error
	onFail      func()
}

func (s *scenarioThreads) Get(
	_ context.Context,
	_ string,
) (
	agent.Thread,
	error,
) {
	if s.held.ID == "" {
		return agent.Thread{}, problem.ErrNotFound
	}
	return s.held, nil
}

func (s *scenarioThreads) Create(
	_ context.Context,
	spec agent.ThreadSpec,
) (
	agent.Thread,
	error,
) {
	s.held = agent.Thread{ID: spec.ID, State: "pending", Prompt: spec.Prompt}
	return s.held, nil
}

func (s *scenarioThreads) Start(
	_ context.Context,
	_ string,
) (
	agent.Thread,
	error,
) {
	if s.unstartable != nil {
		return s.held, s.unstartable
	}
	s.held.State = "ready"
	return s.held, nil
}

func (s *scenarioThreads) Fail(
	_ context.Context,
	_ string,
	reason string,
) (
	agent.Thread,
	error,
) {
	s.held.State, s.held.Reason = "failed", reason
	if hook := s.onFail; hook != nil {
		s.onFail = nil
		hook()
	}
	return s.held, nil
}

func (s *scenarioThreads) Retry(
	_ context.Context,
	_ string,
) (
	agent.Thread,
	error,
) {
	s.held.State, s.held.Reason = "pending", ""
	return s.held, nil
}

func (s *scenarioThreads) Move(
	_ context.Context,
	_ string,
	_ ledgermove.Move,
) (
	bool,
	error,
) {
	return false, nil
}

func (s *scenarioThreads) ApplyMove(
	_ context.Context,
	_ string,
	_ string,
	_ string,
) error {
	return nil
}

type scenarioOperations struct {
	held  domainoperation.Operation
	data  sync.Mutex
	gate  sync.Mutex
	asked chan struct{}
}

func (s *scenarioOperations) Settle(
	_ context.Context,
	_ string,
	act func(domainoperation.Operation) error,
) error {
	if !s.gate.TryLock() {
		s.asked <- struct{}{}
		s.gate.Lock()
	}
	defer s.gate.Unlock()
	return act(s.snapshot())
}

func (s *scenarioOperations) During(
	ctx context.Context,
	id string,
	attempt int,
	act func() error,
) error {
	return s.Settle(ctx, id, func(op domainoperation.Operation) error {
		if op.Attempt != attempt {
			return problem.ErrConflict
		}
		return act()
	})
}

func (s *scenarioOperations) snapshot() domainoperation.Operation {
	s.data.Lock()
	defer s.data.Unlock()
	return s.held
}

func (s *scenarioOperations) set(
	next domainoperation.Operation,
	err error,
) (
	domainoperation.Operation,
	error,
) {
	s.data.Lock()
	defer s.data.Unlock()
	if err == nil {
		s.held = next
	}
	return s.held, err
}

func (s *scenarioOperations) Start(
	_ context.Context,
	spec fact.Spec,
) (
	domainoperation.Operation,
	error,
) {
	accepted := domainoperation.Operation{
		ID:     spec.ID,
		Kind:   spec.Kind,
		Space:  spec.Subject.Space,
		State:  domainoperation.Accepted,
		Action: spec.Intent.Action,
	}
	return s.set(accepted.Start(time.Time{}))
}

func (s *scenarioOperations) Get(
	_ context.Context,
	_ string,
) (
	*domainoperation.Operation,
	error,
) {
	held := s.snapshot()
	return &held, nil
}

func (s *scenarioOperations) Open(
	_ context.Context,
	_ domainoperation.Kind,
	_ string,
) (
	[]domainoperation.Operation,
	error,
) {
	return []domainoperation.Operation{s.held}, nil
}

func (s *scenarioOperations) Finish(
	_ context.Context,
	_ string,
) (
	domainoperation.Operation,
	error,
) {
	return s.set(s.held.Succeed(time.Time{}))
}

func (s *scenarioOperations) Fail(
	_ context.Context,
	_ string,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	return s.set(s.held.Fail(time.Time{}, problem.Of(cause)))
}

func (s *scenarioOperations) Reject(
	_ context.Context,
	_ string,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	return s.set(s.held.Reject(time.Time{}, problem.Of(cause)))
}

func (s *scenarioOperations) Progress(
	_ context.Context,
	_ string,
	item domainoperation.Item,
) (
	domainoperation.Operation,
	error,
) {
	s.data.Lock()
	defer s.data.Unlock()
	s.held.Items = append(s.held.Items, item)
	return s.held, nil
}

func (s *scenarioOperations) Store(
	_ context.Context,
	_ string,
	intent fact.Intent,
) error {
	s.held.Action = intent.Action
	return nil
}

func (s *scenarioOperations) BeginAttempt(
	_ context.Context,
	_ string,
) (
	idempotency.Key,
	error,
) {
	_, err := s.set(s.held.Retry(time.Time{}))
	return s.held.AttemptKey(), err
}

type scenarioFolders struct {
	layout tree.Tree
}

func (s scenarioFolders) Tree(
	_ context.Context,
	_ string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: s.layout}, nil
}

func (s scenarioFolders) Folder(
	_ context.Context,
	_ string,
	id string,
) (
	domainfolder.Folder,
	bool,
	error,
) {
	held, found := s.layout.Folder(id)
	return held, found, nil
}

func (s scenarioFolders) PlacedFolder(
	_ context.Context,
	_ thread.ID,
) (
	string,
	bool,
	error,
) {
	return madeFolder, true, nil
}

type scenarioGit struct {
	onAnswer func()
	refused  error
}

func (s *scenarioGit) DeclaresFooter(
	_ context.Context,
	_ extension.ID,
) (
	bool,
	error,
) {
	return true, nil
}

func (s *scenarioGit) DeclaresSubmit(
	_ context.Context,
	_ extension.ID,
	_ string,
) (
	bool,
	error,
) {
	return true, nil
}

func (s *scenarioGit) Footers(
	_ context.Context,
) (
	[]extension.ID,
	error,
) {
	return []extension.ID{gitExt}, nil
}

func (s *scenarioGit) Footer(
	_ context.Context,
	_ pull.Input,
) (
	pull.Answer,
	error,
) {
	if hook := s.onAnswer; hook != nil {
		s.onAnswer = nil
		hook()
	}
	return pull.Answer{Submit: "git.new-thread"}, s.refused
}

func (s *scenarioGit) Submit(
	_ context.Context,
	_ submit.Call,
) (
	submit.Result,
	error,
) {
	return submit.Result{Folder: madeKey}, s.refused
}

type scenarioRetries struct{}

func (scenarioRetries) Submit(
	_ context.Context,
	_ call.RetryCall,
) (
	submit.Result,
	error,
) {
	return submit.Result{Folder: madeKey}, nil
}

func scenarioLayout(
	t *testing.T,
) (
	layout tree.Tree,
) {
	t.Helper()
	layout = tree.Empty(spaceID)
	for index, id := range []string{repoFolder, madeFolder} {
		held, err := domainfolder.New(id, spaceID, domainfolder.ExtensionOwner(gitExt), []string{"repo-key", madeKey}[index])
		require.NoError(t, err)
		layout, err = layout.InsertFolder(held, index)
		require.NoError(t, err)
	}
	return layout
}

func TestAThreadWhoseFirstAttemptFailsIsRetryable(t *testing.T) {
	threads := &scenarioThreads{}
	operations := &scenarioOperations{}
	git := &scenarioGit{refused: &problem.Error{Code: problem.NeedsApproval, Message: refusal}}
	flows := newthread.New(newthread.Deps{
		Reader:     threads,
		Editor:     threads,
		Relocator:  threads,
		Starter:    operations,
		Settler:    operations,
		Operations: operations,
		Progress:   operations,
		Intents:    operations,
		Folders:    scenarioFolders{layout: scenarioLayout(t)},
		Footing:    git,
		Footers:    git,
		Submits:    git,
		Retries:    scenarioRetries{},
	})
	req := newthread.CreateRequest{ID: threadID, Space: spaceID, Folder: repoFolder, Prompt: "hello", Surface: agent.SurfaceChat}
	_, err := flows.Create.Create(t.Context(), req)
	require.NoError(t, err)

	err = flows.Provision.Run(t.Context(), req)

	require.ErrorIs(t, err, git.refused)
	assert.Equal(t, "failed", threads.held.State)
	assert.Equal(t, refusal, threads.held.Reason)
	require.Equal(t, domainoperation.Failed, operations.held.State)
	assert.Equal(t, refusal, operations.held.Error.Message)
	assert.Equal(t, problem.NeedsApproval, operations.held.Error.Code)

	git.refused = nil
	require.NoError(t, flows.Reprovision.Retry(t.Context(), thread.ID(threadID)))

	assert.Equal(t, "ready", threads.held.State)
	assert.Equal(t, domainoperation.Succeeded, operations.held.State)
}

func refusedFirstAttempt(
	t *testing.T,
) (
	flows newthread.Flows,
	req newthread.CreateRequest,
	threads *scenarioThreads,
	operations *scenarioOperations,
	git *scenarioGit,
) {
	t.Helper()
	threads = &scenarioThreads{}
	operations = &scenarioOperations{asked: make(chan struct{})}
	git = &scenarioGit{refused: &problem.Error{Code: problem.NeedsApproval, Message: refusal}}
	flows = newthread.New(newthread.Deps{
		Reader:     threads,
		Editor:     threads,
		Relocator:  threads,
		Starter:    operations,
		Settler:    operations,
		Operations: operations,
		Progress:   operations,
		Intents:    operations,
		Folders:    scenarioFolders{layout: scenarioLayout(t)},
		Footing:    git,
		Footers:    git,
		Submits:    git,
		Retries:    scenarioRetries{},
	})
	req = newthread.CreateRequest{ID: threadID, Space: spaceID, Folder: repoFolder, Prompt: "hello", Surface: agent.SurfaceChat}
	_, err := flows.Create.Create(t.Context(), req)
	require.NoError(t, err)
	return flows, req, threads, operations, git
}

func TestAnAttemptThatIsOverWritesNothingOfItsFailure(t *testing.T) {
	flows, req, threads, operations, git := refusedFirstAttempt(t)
	git.onAnswer = func() {
		lapsed := operations.snapshot()
		lapsed.State = domainoperation.Lapsed
		_, _ = operations.set(lapsed, nil)
		_, err := operations.BeginAttempt(t.Context(), threadID)
		assert.NoError(t, err)
	}

	err := flows.Provision.Run(t.Context(), req)

	require.ErrorIs(t, err, git.refused)
	assert.Equal(t, "pending", threads.held.State)
	assert.Equal(t, domainoperation.Running, operations.held.State)
	assert.Equal(t, 2, operations.held.Attempt)
	assert.Empty(t, operations.held.Items)
}

func TestARetryAskedWhileTheFailureIsBeingWrittenBeginsAfterIt(t *testing.T) {
	flows, req, threads, operations, git := refusedFirstAttempt(t)
	refused := git.refused
	retried := make(chan error, 1)
	threads.onFail = func() {
		git.refused = nil
		go func() { retried <- flows.Reprovision.Retry(context.Background(), thread.ID(threadID)) }()
		select {
		case <-operations.asked:
		case err := <-retried:
			retried <- err
		}
	}

	require.ErrorIs(t, flows.Provision.Run(t.Context(), req), refused)

	require.NoError(t, <-retried)
	assert.Equal(t, "ready", threads.held.State)
	assert.Equal(t, domainoperation.Succeeded, operations.held.State)
}

func topLevel(
	t *testing.T,
	threads *scenarioThreads,
	operations *scenarioOperations,
) (
	flows newthread.Flows,
	req newthread.CreateRequest,
) {
	t.Helper()
	git := &scenarioGit{}
	flows = newthread.New(newthread.Deps{
		Reader:     threads,
		Editor:     threads,
		Relocator:  threads,
		Starter:    operations,
		Settler:    operations,
		Operations: operations,
		Progress:   operations,
		Intents:    operations,
		Folders:    scenarioFolders{layout: scenarioLayout(t)},
		Footing:    git,
		Footers:    git,
		Submits:    git,
		Retries:    scenarioRetries{},
	})
	req = newthread.CreateRequest{ID: threadID, Space: spaceID, Prompt: "hello", Surface: agent.SurfaceChat}
	return flows, req
}

func TestAThreadAtTheTopOfASpaceThatCouldNotStartIsRetried(t *testing.T) {
	threads := &scenarioThreads{unstartable: problem.New(problem.Conflict, refusal)}
	operations := &scenarioOperations{}
	flows, req := topLevel(t, threads, operations)
	_, err := flows.Create.Create(t.Context(), req)
	require.Error(t, err)
	require.Equal(t, "failed", threads.held.State)
	threads.unstartable = nil

	require.NoError(t, flows.Reprovision.Retry(t.Context(), thread.ID(threadID)))

	assert.Equal(t, "ready", threads.held.State)
	assert.Equal(t, domainoperation.Succeeded, operations.held.State)
}

func TestAFirstStartAtTheTopOfASpaceLaunchesTheThread(t *testing.T) {
	threads := &scenarioThreads{}
	operations := &scenarioOperations{}
	flows, req := topLevel(t, threads, operations)
	_, err := flows.Create.Create(t.Context(), req)
	require.NoError(t, err)

	require.NoError(t, flows.Provision.Run(t.Context(), req))

	assert.Equal(t, "ready", threads.held.State)
	assert.Equal(t, domainoperation.Succeeded, operations.held.State)
}
