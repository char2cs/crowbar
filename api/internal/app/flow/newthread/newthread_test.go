package newthread_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const (
	threadID  = "0b0c4f4e-5d1c-4a52-9a52-111111111111"
	spaceID   = "space-1"
	gitFolder = "repo"
	userDir   = "notes"
	gitExt    = domain.ExtensionID("git")
	submitID  = "git.new-thread"
)

var errStore = errors.New("store failed")

type fakeThreads struct {
	records map[string]agent.Thread
	created []agent.ThreadSpec
	started []string
	order   *[]string
	failOn  string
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
	f.created = append(f.created, spec)
	record = agent.Thread{ID: spec.ID, State: "pending"}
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
	return agent.Thread{ID: id, State: "ready"}, nil
}

type fakeOperations struct {
	started  []operation.Spec
	intents  map[string]operation.Intent
	finished []string
	order    *[]string
	failOn   string
}

func (f *fakeOperations) Start(
	_ context.Context,
	spec operation.Spec,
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

func (f *fakeOperations) Store(
	_ context.Context,
	id string,
	intent operation.Intent,
) error {
	*f.order = append(*f.order, "operation.store")
	if f.failOn == "store" {
		return errStore
	}
	f.intents[id] = intent
	return nil
}

func (f *fakeOperations) Finish(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.finished = append(f.finished, id)
	return domainoperation.Operation{ID: id}, nil
}

type fakeFolders struct {
	tree domainfolder.Tree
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
	footers map[domain.ExtensionID]bool
	submits map[string]bool
}

func (f *fakeExtensions) DeclaresFooter(
	_ context.Context,
	extension domain.ExtensionID,
) (
	bool,
	error,
) {
	return f.footers[extension], nil
}

func (f *fakeExtensions) DeclaresSubmit(
	_ context.Context,
	extension domain.ExtensionID,
	submit string,
) (
	bool,
	error,
) {
	return f.submits[extension.String()+"/"+submit], nil
}

type rig struct {
	flow       *newthread.Newthread
	threads    *fakeThreads
	operations *fakeOperations
	extensions *fakeExtensions
	order      *[]string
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
	tree, err := domainfolder.Empty(spaceID).InsertFolder(owned, 0)
	require.NoError(t, err)
	tree, err = tree.InsertFolder(user, 1)
	require.NoError(t, err)
	r = rig{
		threads:    &fakeThreads{records: map[string]agent.Thread{}, order: order},
		operations: &fakeOperations{intents: map[string]operation.Intent{}, order: order},
		extensions: &fakeExtensions{
			footers: map[domain.ExtensionID]bool{gitExt: true},
			submits: map[string]bool{"git/" + submitID: true},
		},
		order: order,
	}
	r.flow = newthread.New(r.threads, r.operations, r.operations, r.operations, fakeFolders{tree: tree}, r.extensions)
	return r
}

func request(
	mutate func(*newthread.CreateRequest),
) (
	req newthread.CreateRequest,
) {
	req = newthread.CreateRequest{ID: threadID, Space: spaceID, Folder: userDir, Prompt: "hello", Surface: agent.SurfaceChat}
	if mutate != nil {
		mutate(&req)
	}
	return req
}

func problemNotFound() error {
	return problem.New(problem.NotFound, "thread: not found")
}

func withFooter(
	entry newthread.CreateFooter,
) func(*newthread.CreateRequest) {
	return func(req *newthread.CreateRequest) {
		req.Footer = []newthread.CreateFooter{entry}
	}
}
