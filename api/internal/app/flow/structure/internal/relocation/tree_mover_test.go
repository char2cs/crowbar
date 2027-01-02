package relocation_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/relocation"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	spaceID    = "s1"
	gitOwner   = extension.ID("git")
	lockReason = "Read-only: this branch is locked"
)

const (
	otherOwner = extension.ID("other")
	spaceRoot  = "/space"
)

var errBoom = errors.New("boom")

type treeRepo struct {
	tree  tree.Tree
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
	working threadview.Working,
) (
	tree.Tree,
	error,
) {
	moved, err := r.tree.MoveFolder(id, parent, index, working)
	if err != nil {
		return tree.Tree{}, err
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
	working threadview.Working,
) (
	tree.Tree,
	error,
) {
	stored, _ := r.tree.Folder(id)
	moved, err := r.tree.MoveFolder(id, stored.Parent, index, working)
	if err != nil {
		return tree.Tree{}, err
	}
	r.tree = moved
	r.trace = append(r.trace, "reorder:"+id)
	return moved, nil
}

func (r *treeRepo) Put(
	_ context.Context,
	_ string,
	id thread.ID,
	drop domainfolder.Drop,
) error {
	moved, err := r.tree.MoveThread(id, drop.At, r.tree.DropIndex(id.String(), drop))
	if err != nil {
		return err
	}
	r.tree = moved
	r.trace = append(r.trace, "place:"+id.String())
	return nil
}

type actionCall struct {
	owner  extension.ID
	action string
	origin event.Origin
	call   shape.CallContext
	values string
}

type extensionsFake struct {
	on            []extension.ID
	rules         map[string][]shape.ConstraintRule
	actionErr     error
	constraintErr error
	onAction      func()
	calls         []actionCall
}

func (f *extensionsFake) On(
	id extension.ID,
) bool {
	return slices.Contains(f.on, id)
}

func (f *extensionsFake) Constraints(
	_ context.Context,
	_ extension.ID,
	folderID string,
) (
	rules []shape.ConstraintRule,
	err error,
) {
	return f.rules[folderID], f.constraintErr
}

func (f *extensionsFake) Action(
	_ context.Context,
	id extension.ID,
	action string,
	origin event.Origin,
	call shape.CallContext,
	values string,
) (
	result wittypes.ActionResult,
	err error,
) {
	f.calls = append(f.calls, actionCall{owner: id, action: action, origin: origin, call: call, values: values})
	if f.onAction != nil {
		f.onAction()
	}
	return wittypes.ActionResult{}, f.actionErr
}

func ownersOn(
	owners ...extension.ID,
) []extension.ID {
	return owners
}

func newExtensions() *extensionsFake {
	return &extensionsFake{
		on:    ownersOn(gitOwner, otherOwner),
		rules: map[string][]shape.ConstraintRule{},
	}
}

type threadsFake struct {
	records map[string]agent.Thread
	ready   bool
	moves   []ledgermove.Move
	applied []string
	waiting map[string]string
	with    map[string]string
	moving  error
	lands   string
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
	move ledgermove.Move,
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

func (f *threadsFake) CancelMove(
	_ context.Context,
	id string,
	withdrawal ledgermove.Withdrawal,
) (
	withdrawn string,
	err error,
) {
	if f.lands != "" {
		landed := f.records[id]
		landed.Cwd = f.lands
		f.records[id] = landed
		delete(f.waiting, id)
	}
	pending := ledgermove.Move{RequestID: f.waiting[id]}
	if pending.RequestID == "" || !withdrawal.Concerns(pending) {
		return "", f.err
	}
	if f.moving != nil {
		return "", f.moving
	}
	delete(f.waiting, id)
	return pending.RequestID, f.err
}

func (f *threadsFake) Latest(
	_ context.Context,
	id string,
) (
	move ledgermove.Move,
	found bool,
	err error,
) {
	requestID, waits := f.waiting[id]
	if !waits {
		return ledgermove.Move{}, false, nil
	}
	return ledgermove.Move{Phase: ledgermove.Requested, RequestID: requestID, To: "elsewhere", With: f.with[id]}, true, nil
}

func (f *threadsFake) LetIn(
	context.Context,
	string,
	string,
	string,
	[]string,
) error {
	return nil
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

type workingSet map[thread.ID]bool

func (w workingSet) IsWorking(
	id thread.ID,
) bool {
	return w[id]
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
	placements map[thread.ID]domainfolder.Placement,
) *moveWorld {
	return &moveWorld{
		repo:       &treeRepo{tree: tree.Load(spaceID, folders, placements)},
		threads:    &threadsFake{records: map[string]agent.Thread{}, waiting: map[string]string{}},
		extensions: newExtensions(),
		working:    workingSet{},
	}
}

func (w *moveWorld) trace(
	entry string,
) {
	w.repo.trace = append(w.repo.trace, entry)
}

func (w *moveWorld) mover() relocation.Mover {
	return relocation.New(w.repo, w.threads, w.threads, w.spaces, w.extensions, w.extensions, w.extensions, w.threads, w.working)
}

func ownedBy(
	id string,
	parent string,
	owner extension.ID,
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

	_, err := w.mover().MoveFolder(context.Background(), request.MoveFolder{Space: spaceID, ID: "u", Parent: ""})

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

func user(
	id string,
	parent string,
) domainfolder.Folder {
	return domainfolder.Restore(
		domainfolder.Folder{ID: id, Space: spaceID, Parent: parent},
		domainfolder.UserOwner(),
		"",
	)
}
