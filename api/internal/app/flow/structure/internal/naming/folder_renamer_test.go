package naming_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/folder/option"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/naming"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/refusal"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	spaceID      = "s1"
	gitOwner     = extension.ID("git")
	renameAction = "git.rename"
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

func (r *treeRepo) Rename(
	_ context.Context,
	_ string,
	id string,
	label string,
) (
	tree.Tree,
	error,
) {
	renamed, err := r.tree.Rename(id, label)
	if err != nil {
		return tree.Tree{}, err
	}
	r.tree = renamed
	r.trace = append(r.trace, "rename:"+id)
	return renamed, nil
}

type actionCall struct {
	owner  extension.ID
	action string
	origin event.Origin
	call   shape.CallContext
	values string
}

type extensionsFake struct {
	on           []extension.ID
	renameAction string
	actionErr    error
	calls        []actionCall
}

func (f *extensionsFake) On(
	id extension.ID,
) bool {
	return slices.Contains(f.on, id)
}

func (f *extensionsFake) RenameAction(
	extension.ID,
) (
	action string,
	declared bool,
) {
	return f.renameAction, f.renameAction != ""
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
	return wittypes.ActionResult{}, f.actionErr
}

func ownersOn(
	owners ...extension.ID,
) []extension.ID {
	return owners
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

type renameRig struct {
	repo       *treeRepo
	extensions *extensionsFake
}

const spaceRoot = "/space"

type spacesFake struct{}

func (spacesFake) Get(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return space.Space{ID: id, Root: spaceRoot}, nil
}

func (w *renameRig) holdFixed() {
	fixed := ownedBy("repo", "", gitOwner, "repo:/r")
	fixed.Options = option.Options{Fixed: true}
	w.repo.tree = tree.Load(spaceID, []domainfolder.Folder{fixed}, nil)
}

func renameWorld() *renameRig {
	folders := []domainfolder.Folder{
		user("plain", ""),
		ownedBy("repo", "", gitOwner, "repo:/r"),
	}
	return &renameRig{
		repo:       &treeRepo{tree: tree.Load(spaceID, folders, nil)},
		extensions: &extensionsFake{on: ownersOn(gitOwner), renameAction: renameAction},
	}
}

func TestRename_UserFolderIsRenamedByCore(t *testing.T) {
	w := renameWorld()

	err := naming.New(w.repo, w.extensions, w.extensions, w.extensions, spacesFake{}).Rename(context.Background(), spaceID, "plain", "  Work ")

	require.NoError(t, err)
	assert.Equal(t, []string{"rename:plain"}, w.repo.trace)
	renamed, _ := w.repo.tree.Folder("plain")
	assert.Equal(t, "Work", renamed.Style.Label)
	assert.Empty(t, w.extensions.calls)
}

func TestRename_Refusals(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		label    string
		prepare  func(*renameRig)
		wantErr  error
		wantCode problem.Code
	}{
		{"owner declares no rename", "repo", "x", func(w *renameRig) { w.extensions.renameAction = "" }, naming.ErrRenameNotOffered, problem.Conflict},
		{"owner is off", "repo", "x", func(w *renameRig) { w.extensions.on = ownersOn() }, refusal.ErrOwnerOff, problem.Unavailable},
		{"a fixed row", "repo", "x", func(w *renameRig) { w.holdFixed() }, nil, problem.Forbidden},
		{"unknown folder", "nope", "x", nil, nil, problem.NotFound},
		{"blank name on a user folder", "plain", "   ", nil, nil, problem.InvalidArgument},
		{"the owner's action fails", "repo", "x", func(w *renameRig) { w.extensions.actionErr = errBoom }, errBoom, problem.Internal},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := prepared(renameWorld(), tc.prepare)

			err := naming.New(w.repo, w.extensions, w.extensions, w.extensions, spacesFake{}).Rename(context.Background(), spaceID, tc.id, tc.label)

			require.Error(t, err)
			assert.Equal(t, tc.wantCode, problem.CodeOf(err))
			requireIsWhenSet(t, err, tc.wantErr)
			assert.Empty(t, w.repo.trace)
		})
	}
}

func TestRename_TreeErrorSurfaces(t *testing.T) {
	w := renameWorld()
	w.repo.err = errors.New("tree unavailable")

	err := naming.New(w.repo, w.extensions, w.extensions, w.extensions, spacesFake{}).Rename(context.Background(), spaceID, "plain", "x")

	require.ErrorIs(t, err, w.repo.err)
}

func TestRename_CarriesTheRequestTrace(t *testing.T) {
	w := renameWorld()
	ctx := trace.WithID(context.Background(), "trace-9")

	err := naming.New(w.repo, w.extensions, w.extensions, w.extensions, spacesFake{}).Rename(ctx, spaceID, "repo", "crowbar")

	require.NoError(t, err)
	assert.Equal(t, trace.ID("trace-9"), w.extensions.calls[0].call.TraceID)
}

func TestRename_OwnedFolderIsHandedToTheOwner(t *testing.T) {
	w := renameWorld()

	err := naming.New(w.repo, w.extensions, w.extensions, w.extensions, spacesFake{}).Rename(context.Background(), spaceID, "repo", "crowbar")

	require.NoError(t, err)
	require.Len(t, w.extensions.calls, 1)
	assert.Equal(t, spaceRoot, w.extensions.calls[0].call.SpaceRoot)
	call := w.extensions.calls[0]
	assert.Equal(t, gitOwner, call.owner)
	assert.Equal(t, renameAction, call.action)
	assert.Equal(t, event.UserOrigin(), call.origin)
	assert.Equal(t, "repo", call.call.FolderID)
	assert.Equal(t, shape.FolderKey("repo:/r"), call.call.FolderKey)
	assert.Equal(t, map[string]any{"name": "crowbar"}, mustJSON(t, call.values))
	assert.Empty(t, w.repo.trace)
}
