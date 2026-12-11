package structure_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	otherOwner = domain.ExtensionID("other")
	spaceRoot  = "/space"
)

type treeRepo struct {
	tree  domainfolder.Tree
	trace []string
	err   error
}

func (r *treeRepo) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: r.tree}, r.err
}

func (r *treeRepo) Move(
	_ context.Context,
	_ string,
	id string,
	parent string,
	index int,
	working domainfolder.Working,
) (
	domainfolder.Tree,
	error,
) {
	moved, err := r.tree.MoveFolder(id, parent, index, working)
	if err != nil {
		return domainfolder.Tree{}, err
	}
	r.tree = moved
	r.trace = append(r.trace, "move:"+id+">"+parent)
	return moved, nil
}

func (r *treeRepo) Reorder(
	_ context.Context,
	_ string,
	id string,
	index int,
	working domainfolder.Working,
) (
	domainfolder.Tree,
	error,
) {
	stored, _ := r.tree.Folder(id)
	moved, err := r.tree.MoveFolder(id, stored.Parent, index, working)
	if err != nil {
		return domainfolder.Tree{}, err
	}
	r.tree = moved
	r.trace = append(r.trace, "reorder:"+id)
	return moved, nil
}

func (r *treeRepo) Place(
	_ context.Context,
	_ string,
	thread domain.ThreadID,
	at domainfolder.Placement,
	working domainfolder.Working,
) error {
	moved, err := r.tree.MoveThread(thread, at, at.Order, working)
	if err != nil {
		return err
	}
	r.tree = moved
	r.trace = append(r.trace, "place:"+thread.String())
	return nil
}

func (r *treeRepo) Create(
	_ context.Context,
	_ string,
	id string,
	parent string,
	label string,
	index int,
) (
	domainfolder.Tree,
	error,
) {
	created, err := domainfolder.New(id, spaceID, domainfolder.UserOwner(), "")
	if err != nil {
		return domainfolder.Tree{}, err
	}
	created.Parent = parent
	created.Style.Label = label
	inserted, err := r.tree.InsertFolder(created, index)
	if err != nil {
		return domainfolder.Tree{}, err
	}
	r.tree = inserted
	r.trace = append(r.trace, "create:"+id)
	return inserted, nil
}

func (r *treeRepo) Rename(
	_ context.Context,
	_ string,
	id string,
	label string,
) (
	domainfolder.Tree,
	error,
) {
	renamed, err := r.tree.Rename(id, label)
	if err != nil {
		return domainfolder.Tree{}, err
	}
	r.tree = renamed
	r.trace = append(r.trace, "rename:"+id)
	return renamed, nil
}

func (r *treeRepo) NearestOwned(
	_ context.Context,
	_ string,
	from string,
) (
	nearest domainfolder.Folder,
	found bool,
	err error,
) {
	for id := from; id != ""; {
		stored, known := r.tree.Folder(id)
		if !known {
			return domainfolder.Folder{}, false, r.err
		}
		if !stored.Owner().IsUser() {
			return stored, true, r.err
		}
		id = stored.Parent
	}
	return domainfolder.Folder{}, false, r.err
}

type actionCall struct {
	owner  domain.ExtensionID
	action string
	origin domain.Origin
	call   extension.CallContext
	values string
}

type extensionsFake struct {
	catalogue     registry.Catalogue
	rules         map[string][]extension.ConstraintRule
	renameAction  string
	retryAction   string
	actionErr     error
	constraintErr error
	onAction      func()
	calls         []actionCall
}

func (f *extensionsFake) Catalogue() registry.Catalogue {
	return f.catalogue
}

func (f *extensionsFake) Constraints(
	_ context.Context,
	_ domain.ExtensionID,
	folderID string,
) (
	rules []extension.ConstraintRule,
	err error,
) {
	return f.rules[folderID], f.constraintErr
}

func (f *extensionsFake) RenameAction(
	domain.ExtensionID,
) (
	action string,
	declared bool,
) {
	return f.renameAction, f.renameAction != ""
}

func (f *extensionsFake) RetryAction(
	domain.ExtensionID,
) (
	action string,
	declared bool,
) {
	return f.retryAction, f.retryAction != ""
}

func (f *extensionsFake) Action(
	_ context.Context,
	id domain.ExtensionID,
	action string,
	origin domain.Origin,
	call extension.CallContext,
	values string,
) (
	result runtime.ActionResult,
	err error,
) {
	f.calls = append(f.calls, actionCall{owner: id, action: action, origin: origin, call: call, values: values})
	if f.onAction != nil {
		f.onAction()
	}
	return runtime.ActionResult{}, f.actionErr
}

func catalogueOn(
	owners ...domain.ExtensionID,
) registry.Catalogue {
	var provisions []registry.Provision
	for _, owner := range owners {
		provisions = append(provisions, registry.Provision{Provider: owner, Available: true})
	}
	return registry.Catalogue{Interfaces: provisions}
}

func newExtensions() *extensionsFake {
	return &extensionsFake{
		catalogue: catalogueOn(gitOwner, otherOwner),
		rules:     map[string][]extension.ConstraintRule{},
	}
}

type threadsFake struct {
	records map[string]agent.Thread
	ready   bool
	moves   []ledger.Move
	applied []string
	err     error
}

func (f *threadsFake) Get(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	return f.records[id], f.err
}

func (f *threadsFake) Move(
	_ context.Context,
	_ string,
	move ledger.Move,
) (
	bool,
	error,
) {
	f.moves = append(f.moves, move)
	return f.ready, f.err
}

func (f *threadsFake) ApplyMove(
	_ context.Context,
	_ string,
	requestID string,
	_ string,
) error {
	f.applied = append(f.applied, requestID)
	return f.err
}

type spacesFake struct {
	err error
}

func (f spacesFake) Get(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return space.Space{ID: id, Root: spaceRoot}, f.err
}

type workingSet map[domain.ThreadID]bool

func (w workingSet) IsWorking(
	thread domain.ThreadID,
) bool {
	return w[thread]
}

type moveWorld struct {
	repo       *treeRepo
	threads    *threadsFake
	extensions *extensionsFake
	spaces     spacesFake
	working    workingSet
}

func newMoveWorld(
	folders []domainfolder.Folder,
	placements map[domain.ThreadID]domainfolder.Placement,
) *moveWorld {
	return &moveWorld{
		repo:       &treeRepo{tree: domainfolder.Load(spaceID, folders, placements)},
		threads:    &threadsFake{records: map[string]agent.Thread{}},
		extensions: newExtensions(),
		working:    workingSet{},
	}
}

func (w *moveWorld) trace(
	entry string,
) {
	w.repo.trace = append(w.repo.trace, entry)
}

func (w *moveWorld) mover() *structure.Mover {
	return structure.NewMover(w.repo, w.repo, w.threads, w.spaces, w.extensions, w.working)
}

func ownedBy(
	id string,
	parent string,
	owner domain.ExtensionID,
	key string,
) domainfolder.Folder {
	return domainfolder.Restore(
		domainfolder.Folder{ID: id, Space: spaceID, Parent: parent, OwnerKey: key},
		domainfolder.ExtensionOwner(owner),
		"",
	)
}

func atPath(
	stored domainfolder.Folder,
	path string,
) domainfolder.Folder {
	stored.Path = path
	return stored
}

func TestMover_ConstructedFromItsPorts(t *testing.T) {
	w := newMoveWorld([]domainfolder.Folder{user("u", "")}, nil)

	_, err := w.mover().MoveFolder(context.Background(), structure.MoveFolderRequest{Space: spaceID, ID: "u", Parent: ""})

	require.NoError(t, err)
	assert.Equal(t, []string{"reorder:u"}, w.repo.trace)
}

func mustJSON(
	t *testing.T,
	raw string,
) (
	decoded map[string]any,
) {
	t.Helper()
	require.NoError(t, json.Unmarshal([]byte(raw), &decoded))
	return decoded
}

func expectOutcome(
	t *testing.T,
	err error,
	code problem.Code,
	text string,
) {
	t.Helper()
	if code == "" {
		require.NoError(t, err)
		return
	}
	require.Error(t, err)
	assert.Equal(t, code, problem.CodeOf(err))
	assert.Contains(t, err.Error(), text)
}

func requireIsWhenSet(
	t *testing.T,
	err error,
	target error,
) {
	t.Helper()
	if target != nil {
		require.ErrorIs(t, err, target)
	}
}

func prepared[W any](
	world W,
	change func(W),
) W {
	if change != nil {
		change(world)
	}
	return world
}

func (w *moveWorld) traceAction() {
	w.trace("action")
}
