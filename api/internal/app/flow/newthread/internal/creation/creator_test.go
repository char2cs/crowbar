package creation_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/creation"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const (
	threadID  = "0b0c4f4e-5d1c-4a52-9a52-111111111111"
	spaceID   = "space-1"
	gitFolder = "repo"
	userDir   = "notes"
	gitExt    = domainextension.ID("git")
	submitID  = "git.new-thread"
)

var (
	errStore   = errors.New("store failed")
	errRefused = problem.New(problem.InvalidArgument, "no such permission level")
)

type fakeThreads struct {
	records map[string]agent.Thread
	created []agent.ThreadSpec
	started []string
	order   *[]string
	failOn  string
}

func (f *fakeThreads) failDelivery(
	id string,
) (
	agent.Thread,
	error,
) {
	f.records[id] = agent.Thread{ID: id, State: "failed", Reason: errStore.Error()}
	return f.records[id], errStore
}

func (f *fakeThreads) Get(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	record, found := f.records[id]
	if !found {
		return agent.Thread{}, problemNotFound()
	}
	return record, nil
}

func (f *fakeThreads) Create(
	_ context.Context,
	spec agent.ThreadSpec,
) (
	record agent.Thread,
	err error,
) {
	*f.order = append(*f.order, "thread.create")
	if f.failOn == "create" {
		return agent.Thread{}, errStore
	}
	if f.failOn == "refuse" {
		return agent.Thread{}, errRefused
	}
	f.created = append(f.created, spec)
	record = agent.Thread{ID: spec.ID, State: "pending", PromptID: spec.PromptID}
	f.records[spec.ID] = record
	return record, nil
}

func (f *fakeThreads) Start(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	f.started = append(f.started, id)
	if f.failOn == "start" {
		return agent.Thread{}, errStore
	}
	if f.failOn == "deliver" {
		return f.failDelivery(id)
	}
	if f.failOn == "started" {
		return agent.Thread{ID: id, State: "ready"}, agent.ErrThreadStarted
	}
	return agent.Thread{ID: id, State: "ready"}, nil
}

type fakeOperations struct {
	started  []fact.Spec
	finished []string
	rejected []error
	order    *[]string
	failOn   string
}

func (f *fakeOperations) Start(
	_ context.Context,
	spec fact.Spec,
) (
	domainoperation.Operation,
	error,
) {
	*f.order = append(*f.order, "operation.start")
	if f.failOn == "start" {
		return domainoperation.Operation{}, errStore
	}
	f.started = append(f.started, spec)
	return domainoperation.Operation{ID: spec.ID}, nil
}

func (f *fakeOperations) Reject(
	_ context.Context,
	id string,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	f.rejected = append(f.rejected, cause)
	if f.failOn == "settled" {
		return domainoperation.Operation{}, problem.ErrConflict
	}
	if f.failOn == "reject" {
		return domainoperation.Operation{}, errStore
	}
	return domainoperation.Operation{ID: id}, nil
}

func (f *fakeOperations) Finish(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.finished = append(f.finished, id)
	if f.failOn == "settled" {
		return domainoperation.Operation{}, problem.ErrConflict
	}
	if f.failOn == "finish" {
		return domainoperation.Operation{}, errStore
	}
	return domainoperation.Operation{ID: id}, nil
}

type fakeFolders struct {
	tree domaintree.Tree
}

func (f fakeFolders) Tree(
	_ context.Context,
	_ string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: f.tree}, nil
}

type fakeExtensions struct {
	footers map[domainextension.ID]bool
	submits map[string]bool
}

func (f *fakeExtensions) DeclaresFooter(
	_ context.Context,
	extension domainextension.ID,
) (
	bool,
	error,
) {
	return f.footers[extension], nil
}

func (f *fakeExtensions) DeclaresSubmit(
	_ context.Context,
	extension domainextension.ID,
	submit string,
) (
	bool,
	error,
) {
	return f.submits[extension.String()+"/"+submit], nil
}

type rig struct {
	flow       creation.Creator
	threads    *fakeThreads
	operations *fakeOperations
	extensions *fakeExtensions
	failer     *recordedFailer
	order      *[]string
}

type recordedFailer struct {
	causes []error
	err    error
}

func (f *recordedFailer) Run(
	_ context.Context,
	_ string,
	_ int,
	cause error,
) error {
	f.causes = append(f.causes, cause)
	return f.err
}

func newRig(
	t *testing.T,
) (
	r rig,
) {
	t.Helper()
	order := &[]string{}
	owned, err := domainfolder.New(gitFolder, spaceID, domainfolder.ExtensionOwner(gitExt), "repo-key")
	require.NoError(t, err)
	user, err := domainfolder.New(userDir, spaceID, domainfolder.UserOwner(), "")
	require.NoError(t, err)
	user.Style.Label = "Notes"
	tree, err := domaintree.Empty(spaceID).InsertFolder(owned, 0)
	require.NoError(t, err)
	tree, err = tree.InsertFolder(user, 1)
	require.NoError(t, err)
	r = rig{
		threads:    &fakeThreads{records: map[string]agent.Thread{}, order: order},
		operations: &fakeOperations{order: order},
		extensions: &fakeExtensions{
			footers: map[domainextension.ID]bool{gitExt: true},
			submits: map[string]bool{"git/" + submitID: true},
		},
		order: order,
	}
	r.failer = &recordedFailer{}
	r.flow = creation.New(r.threads, r.threads, r.operations, r.operations, fakeFolders{tree: tree}, r.extensions, r.failer, everyAttempt{})
	return r
}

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

func problemNotFound() error {
	return problem.New(problem.NotFound, "thread: not found")
}

func withFooter(
	entry request.Footer,
) func(*request.Request) {
	return func(req *request.Request) {
		req.Footer = []request.Footer{entry}
	}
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
