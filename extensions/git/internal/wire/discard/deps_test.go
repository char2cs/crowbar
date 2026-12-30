package discard_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout/note"

	"github.com/char2cs/crowbar/extensions/guest/handover"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	audit "github.com/char2cs/crowbar/extensions/git/internal/merge/audit"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/request"
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/discard"
	witoperations "github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/types"
)

const (
	scenarioRepoKey = "repo:/work/app"
	scenarioWtKey   = "repo:/work/app/wt:/alloc/feat"
)

type scenario struct {
	folders  *folderSource
	threads  *threadSource
	risk     audit.Risk
	removed  []string
	git      []string
	service  discard.Service
	recorder *recorder
}

func (s *scenario) ForceRemove(
	repo string,
	path string,
) error {
	s.removed = append(s.removed, "force "+path)
	return nil
}

func (s *scenario) ReattachMain(
	repo string,
	branch string,
) {
	s.removed = append(s.removed, "reattach "+branch)
}

func (s *scenario) WorkAtRisk(req audit.RiskRequest) (
	risk audit.Risk,
	err error,
) {
	return s.risk, nil
}

func (s *scenario) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	s.git = append(s.git, dir)
	return cli.Result{}, nil
}

func newScenario() (s *scenario) {
	s = &scenario{
		folders:  &folderSource{folders: scenarioFolders()},
		threads:  &threadSource{listed: map[string][]state.Thread{scenarioWtKey: {{ID: "t-1", State: state.Ready}}}},
		recorder: &recorder{},
	}
	entries := []checkout.Entry{{Path: "/work/app", Branch: "main"}, {Path: "/alloc/feat", Branch: "feat"}}
	s.service = discard.New(wire.NewDeps(wire.Ports{
		Folders:    s.folders,
		Locks:      lockChecker{},
		Worktrees:  &worktreeLister{entries: map[string][]checkout.Entry{"/work/app": entries}},
		Threads:    s.threads,
		Checkouts:  s,
		Roots:      func() []string { return []string{"/alloc"} },
		Merge:      s,
		Defaults:   defaults{"/work/app": "main"},
		Operations: hostoperation.New(s.recorder.imports()),
		Git:        s,
		Logger:     &warnings{},
		Notes:      note.NewKeeper(emptyBook{}, s),
	}))
	return s
}

func scenarioFolders() []spec.Folder {
	return []spec.Folder{
		folderSpec(scenarioRepoKey, nil, pointerTo("/work/app"), "app", spec.PhaseReady),
		folderSpec(scenarioWtKey, pointerTo(scenarioRepoKey), pointerTo("/alloc/feat"), "feat", spec.PhaseReady),
	}
}

func keepRequest(key string) request.Request {
	return request.Request{Space: "space", Key: key, Consent: request.ConsentKeep}
}

func TestDiscardThroughTheServiceRemovesTheSubtree(t *testing.T) {
	s := newScenario()
	if err := s.service.Discard(keepRequest(scenarioWtKey)); err != nil {
		t.Fatalf("discard: %v", err)
	}
	if !slices.Equal(s.threads.deleted, []string{"t-1"}) {
		t.Fatalf("deleted threads %v", s.threads.deleted)
	}
	if !slices.Equal(s.folders.removed, []string{scenarioWtKey}) {
		t.Fatalf("removed folders %v", s.folders.removed)
	}
	if !slices.Equal(s.removed, []string{"force /alloc/feat"}) {
		t.Fatalf("checkouts = %v", s.removed)
	}
}

func TestDiscardThroughTheServiceRefusesWorkAtRisk(t *testing.T) {
	s := newScenario()
	s.risk = audit.Risk{UncommittedFiles: 2}
	err := s.service.Discard(keepRequest(scenarioWtKey))
	var atRisk fault.WorkAtRiskError
	if !errors.As(err, &atRisk) || atRisk.Total().UncommittedFiles != 2 {
		t.Fatalf("err = %v, want work at risk of 2 files", err)
	}
	if len(s.folders.removed)+len(s.threads.deleted)+len(s.removed) != 0 {
		t.Fatalf("removed %v %v %v despite the risk", s.folders.removed, s.threads.deleted, s.removed)
	}
}

func TestDiscardThroughTheServiceSavesTheCheckAndFinishesTheOperation(t *testing.T) {
	s := newScenario()
	if err := s.service.Discard(keepRequest(scenarioWtKey)); err != nil {
		t.Fatalf("discard: %v", err)
	}
	if s.recorder.kind != "git.discard" || len(s.recorder.outcomes) != 1 {
		t.Fatalf("operation %q outcomes %d", s.recorder.kind, len(s.recorder.outcomes))
	}
	if !slices.Equal(s.recorder.saved, []string{checkedState}) {
		t.Fatalf("saved = %v", s.recorder.saved)
	}
}

func TestRemoveRepoThroughTheServiceRemovesEveryFolder(t *testing.T) {
	s := newScenario()
	repoRequest := request.RepoRequest{Space: "space", Key: scenarioRepoKey, Consent: request.ConsentKeep}
	if err := s.service.Remove(repoRequest); err != nil {
		t.Fatalf("remove repo: %v", err)
	}
	for _, key := range []string{scenarioRepoKey, scenarioWtKey} {
		if !slices.Contains(s.folders.removed, key) {
			t.Fatalf("removed folders %v, missing %s", s.folders.removed, key)
		}
	}
}

type folderSource struct {
	folders []spec.Folder
	moved   []string
	removed []string
	err     error
}

func (s *folderSource) List(space string) (
	folders []spec.Folder,
	err error,
) {
	return s.folders, s.err
}

func (s *folderSource) Move(
	_ string,
	key string,
	parent string,
) error {
	s.moved = append(s.moved, key+" > "+parent)
	return s.err
}

func (s *folderSource) Remove(
	space string,
	key string,
) error {
	s.removed = append(s.removed, key)
	return s.err
}

type threadSource struct {
	listed  map[string][]state.Thread
	deleted []string
	err     error
}

func (s *threadSource) List(folder string) (
	listed []state.Thread,
	err error,
) {
	return s.listed[folder], s.err
}

func (s *threadSource) Delete(id string) error {
	s.deleted = append(s.deleted, id)
	return s.err
}

type recorder struct {
	kind     string
	label    string
	folder   *string
	saved    []string
	outcomes []witoperations.Outcome
	failure  *types.Error
}

func (r *recorder) imports() hostoperation.Imports {
	return hostoperation.Imports{
		Release: handover.Free,
		Start: func(
			kind string,
			label string,
			folder cm.Option[types.FolderKey],
			thread cm.Option[string],
		) startResult {
			if r.failure != nil {
				return cm.Err[startResult](*r.failure)
			}
			r.kind, r.label = kind, label
			if held := folder.Some(); held != nil {
				key := string(*held)
				r.folder = &key
			}
			return cm.OK[startResult](witoperations.Operation(1))
		},
		ID: func(handle witoperations.Operation) string { return "op-1" },
		SaveState: func(
			handle witoperations.Operation,
			payload types.JSON,
		) {
			r.saved = append(r.saved, string(payload))
		},
		Finish: func(
			handle witoperations.Operation,
			outcome witoperations.Outcome,
		) unitResult {
			r.outcomes = append(r.outcomes, outcome)
			return cm.OK[unitResult](struct{}{})
		},
		Drop: func(handle witoperations.Operation) {},
	}
}

type lockChecker map[string]bool

func (c lockChecker) Check(
	owner string,
	operation scope.Operation,
) error {
	if c[owner] {
		return veto.RefusedError{Operation: operation, Reason: "locked"}
	}
	return nil
}

type worktreeLister struct {
	entries map[string][]checkout.Entry
	err     error
	listed  []string
}

func (l *worktreeLister) List(repo string) (
	entries []checkout.Entry,
	err error,
) {
	l.listed = append(l.listed, repo)
	return l.entries[repo], l.err
}

type defaults map[string]string

func (d defaults) DefaultBranch(repo string) string {
	return d[repo]
}

type warnings []string

func (w *warnings) Warn(message string) {
	*w = append(*w, message)
}

func folderSpec(
	key string,
	parent *string,
	path *string,
	label string,
	phase spec.Phase,
) spec.Folder {
	return spec.Folder{
		Rev: 4,
		Spec: spec.Spec{
			Key:    key,
			Parent: parent,
			Path:   path,
			Style:  style.Style{Label: label},
			State:  spec.State{Phase: phase},
		},
	}
}

func pointerTo(value string) *string {
	return &value
}

const checkedState = `{"kind":"discard","checked":true}`

type startResult = cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]

type unitResult = cm.Result[types.Error, struct{}, types.Error]

type emptyBook struct{}

func (emptyBook) Find(
	string,
	string,
) (
	held note.Note,
	found bool,
	err error,
) {
	return held, false, nil
}

func (emptyBook) List(string) (
	held []note.Note,
	err error,
) {
	return nil, nil
}

func (emptyBook) Put(
	string,
	note.Note,
) error {
	return nil
}

func (emptyBook) Delete(
	string,
	string,
) error {
	return nil
}
