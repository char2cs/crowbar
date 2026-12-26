package creation_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/creation"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/refusal"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	spaceID  = "s1"
	gitOwner = extension.ID("git")
)

var errBoom = errors.New("boom")

type treeRepo struct {
	tree  tree.Tree
	trace []string
	err   error
}

func (r *treeRepo) Create(
	_ context.Context,
	_ string,
	id string,
	parent string,
	label string,
	index int,
) (
	tree.Tree,
	error,
) {
	created, err := domainfolder.New(id, spaceID, domainfolder.UserOwner(), "")
	if err != nil {
		return tree.Tree{}, err
	}
	created.Parent = parent
	created.Style.Label = label
	inserted, err := r.tree.InsertFolder(created, index)
	if err != nil {
		return tree.Tree{}, err
	}
	r.tree = inserted
	r.trace = append(r.trace, "create:"+id)
	return inserted, nil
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

type extensionsFake struct {
	on []extension.ID
}

func (f *extensionsFake) On(
	id extension.ID,
) bool {
	return slices.Contains(f.on, id)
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

type createRig struct {
	repo       *treeRepo
	extensions *extensionsFake
}

func createWorld() *createRig {
	folders := []domainfolder.Folder{
		user("plain", ""),
		ownedBy("repo", "", gitOwner, "repo:/r"),
		user("inside", "repo"),
	}
	placements := map[thread.ID]domainfolder.Placement{"t1": {Folder: ""}}
	return &createRig{
		repo:       &treeRepo{tree: tree.Load(spaceID, folders, placements)},
		extensions: &extensionsFake{on: ownersOn(gitOwner)},
	}
}

func created() []string {
	return []string{"create:new"}
}

func TestCreate_NewUserFolder(t *testing.T) {
	tests := []struct {
		name      string
		parent    string
		on        []extension.ID
		wantErr   error
		wantCode  problem.Code
		wantTrace []string
	}{
		{"at Space level", "", []extension.ID{gitOwner}, nil, "", created()},
		{"inside a user folder", "plain", []extension.ID{gitOwner}, nil, "", created()},
		{"inside an owned folder whose owner is on", "repo", []extension.ID{gitOwner}, nil, "", created()},
		{"inside a user folder of an owned folder whose owner is on", "inside", []extension.ID{gitOwner}, nil, "", created()},
		{"inside an owned folder whose owner is off", "repo", nil, refusal.ErrOwnerOff, problem.Unavailable, nil},
		{"inside a user folder of an owned folder whose owner is off", "inside", nil, refusal.ErrOwnerOff, problem.Unavailable, nil},
		{"under a thread", "t1", []extension.ID{gitOwner}, nil, problem.TreeNotAContainer, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := createWorld()
			w.extensions.on = ownersOn(tc.on...)

			_, err := creation.New(w.repo, w.extensions).Create(
				context.Background(),
				request.Create{Space: spaceID, ID: "new", Parent: tc.parent, Label: "  Group  "},
			)

			expectOutcome(t, err, tc.wantCode, "")
			requireIsWhenSet(t, err, tc.wantErr)
			assert.Equal(t, tc.wantTrace, w.repo.trace)
		})
	}
}

func TestCreate_TheFolderIsTheUsersWithATrimmedLabel(t *testing.T) {
	w := createWorld()

	layout, err := creation.New(w.repo, w.extensions).Create(
		context.Background(),
		request.Create{Space: spaceID, ID: "new", Parent: "plain", Label: "  Group  "},
	)

	require.NoError(t, err)
	made, found := layout.Folder("new")
	require.True(t, found)
	assert.True(t, made.Owner().IsUser())
	assert.Equal(t, "Group", made.Style.Label)
	assert.Equal(t, "plain", made.Parent)
}

func TestCreate_RepositoryErrorSurfaces(t *testing.T) {
	w := createWorld()
	w.repo.err = errBoom

	_, err := creation.New(w.repo, w.extensions).Create(
		context.Background(),
		request.Create{Space: spaceID, ID: "new", Parent: "plain", Label: "Group"},
	)

	require.ErrorIs(t, err, errBoom)
}
