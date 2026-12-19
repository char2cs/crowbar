package folder_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	spaceID  = "space-1"
	gitOwner = domainextension.ID("git")
	repoKey  = "repo:/src/app"
)

var errBoom = errors.New("boom")

type repo struct {
	snapshot folder.Snapshot
	renamed  []string
	deleted  []string
	images   map[string][]byte
	err      error
}

func (r *repo) Icon(
	_ context.Context,
	_ string,
	id string,
) (
	[]byte,
	error,
) {
	image, found := r.images[id]
	if !found {
		return nil, problem.ErrNotFound
	}
	return image, nil
}

func (r *repo) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	return r.snapshot, r.err
}

func (r *repo) Rename(
	_ context.Context,
	_ string,
	id string,
	label string,
) (
	tree.Tree,
	error,
) {
	r.renamed = append(r.renamed, id+"="+label)
	return r.snapshot.Tree, nil
}

func (r *repo) Delete(
	_ context.Context,
	_ string,
	id string,
	_ threadview.Working,
) (
	tree.Tree,
	error,
) {
	r.deleted = append(r.deleted, id)
	return r.snapshot.Tree, nil
}

type threads struct {
	records []agent.Thread
	err     error
}

func (f threads) Snapshot(
	context.Context,
	string,
) (
	[]agent.Thread,
	int64,
	error,
) {
	return f.records, threadSeq, f.err
}

func (f threads) State(
	context.Context,
	string,
) (
	string,
	error,
) {
	return "idle", nil
}

func (f threads) Delete(
	_ context.Context,
	id string,
) (
	[]string,
	error,
) {
	return []string{id}, nil
}

type operations struct{}

func (operations) HiddenTargets(
	context.Context,
) (
	[]operation.Subject,
	error,
) {
	return nil, nil
}

type actionCall struct {
	owner  domainextension.ID
	action string
	call   extension.CallContext
	values string
	origin origin.Origin
}

type extensions struct {
	catalogue    registry.Catalogue
	rules        map[string][]extension.ConstraintRule
	renameAction string
	iconAction   string
	calls        []actionCall
	actionErr    error
}

func (e *extensions) Catalogue() registry.Catalogue {
	return e.catalogue
}

func (e *extensions) On(
	id domainextension.ID,
) bool {
	return slices.ContainsFunc(e.catalogue.Interfaces, func(provision registry.Provision) bool {
		return provision.Provider == id && provision.Available
	})
}

func (e *extensions) Constraints(
	_ context.Context,
	_ domainextension.ID,
	folderID string,
) (
	[]extension.ConstraintRule,
	error,
) {
	return e.rules[folderID], nil
}

func (e *extensions) RenameAction(
	domainextension.ID,
) (
	string,
	bool,
) {
	return e.renameAction, e.renameAction != ""
}

func (e *extensions) IconAction(
	domainextension.ID,
) (
	string,
	bool,
) {
	return e.iconAction, e.iconAction != ""
}

func (e *extensions) Action(
	_ context.Context,
	id domainextension.ID,
	action string,
	origin origin.Origin,
	call extension.CallContext,
	values string,
) (
	runtime.ActionResult,
	error,
) {
	e.calls = append(e.calls, actionCall{owner: id, action: action, origin: origin, call: call, values: values})
	return runtime.ActionResult{}, e.actionErr
}

type creates struct {
	requests []structure.CreateRequest
	omit     bool
	err      error
}

func (c *creates) Create(
	_ context.Context,
	req structure.CreateRequest,
) (
	tree.Tree,
	error,
) {
	c.requests = append(c.requests, req)
	if c.omit {
		return tree.Tree{}, c.err
	}
	created := userFolder(req.ID, req.Parent)
	return tree.Load(spaceID, []domainfolder.Folder{created}, nil), c.err
}

type moves struct {
	requests []structure.MoveFolderRequest
	err      error
}

func (m *moves) MoveFolder(
	_ context.Context,
	req structure.MoveFolderRequest,
) (
	tree.Tree,
	error,
) {
	m.requests = append(m.requests, req)
	return tree.Tree{}, m.err
}

const (
	folderRev = 7
	folderSeq = 11
	threadSeq = 13
)

type world struct {
	repo       *repo
	threads    threads
	extensions *extensions
	creates    *creates
	moves      *moves
}

func (w world) usecase() usecase.Usecase {
	return usecase.New(
		structure.New(w.repo, w.threads, w.extensions, operations{}),
		w.creates,
		structure.NewRenamer(w.repo, w.extensions),
		w.moves,
		structure.NewDelete(w.repo, w.threads),
		w.repo,
		w.extensions,
	)
}

func userFolder(
	id string,
	parent string,
) domainfolder.Folder {
	return domainfolder.Restore(
		domainfolder.Folder{ID: id, Space: spaceID, Parent: parent},
		domainfolder.UserOwner(),
		"",
	)
}

func ownedFolder() domainfolder.Folder {
	return domainfolder.Restore(
		domainfolder.Folder{ID: "repo", Space: spaceID, OwnerKey: repoKey},
		domainfolder.ExtensionOwner(gitOwner),
		"",
	)
}

func newWorld(
	folders []domainfolder.Folder,
	placements map[thread.ID]domainfolder.Placement,
	records ...agent.Thread,
) world {
	return world{
		repo: &repo{snapshot: folder.Snapshot{
			Tree:   tree.Load(spaceID, folders, placements),
			Rev:    folderRev,
			Offset: folderSeq,
		}},
		threads: threads{records: records},
		extensions: &extensions{
			catalogue: catalogueOn(),
			rules:     map[string][]extension.ConstraintRule{},
		},
		creates: &creates{},
		moves:   &moves{},
	}
}

func expect(
	t *testing.T,
	err error,
	want error,
) {
	t.Helper()
	if want == nil {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, want)
}

type createCase struct {
	name       string
	in         usecase.CreateInput
	fail       error
	omit       bool
	want       error
	wantLabel  string
	wantMinted bool
}

func (c createCase) run(
	t *testing.T,
) {
	w := newWorld(nil, nil)
	w.creates.err = c.fail
	w.creates.omit = c.omit

	created, err := w.usecase().Writer.Create(context.Background(), c.in)

	expect(t, err, c.want)
	assert.Equal(t, c.want == nil, created.ID != "")
	assert.Equal(t, c.wantLabel, sentLabel(w.creates.requests))
	assert.Equal(t, c.wantMinted, sentMintedID(w.creates.requests))
}

func sentLabel(
	requests []structure.CreateRequest,
) string {
	if len(requests) == 0 {
		return ""
	}
	return requests[0].Label
}

func sentMintedID(
	requests []structure.CreateRequest,
) bool {
	return len(requests) == 1 && requests[0].ID != "" && requests[0].ID != "new"
}

func TestCreate(t *testing.T) {
	in := usecase.CreateInput{Space: spaceID, ID: "new", Label: "  Notes  "}
	minted := usecase.CreateInput{Space: spaceID, Label: "Notes"}
	tests := []createCase{
		{name: "label is trimmed", in: in, wantLabel: "Notes"},
		{name: "id is minted when absent", in: minted, wantLabel: "Notes", wantMinted: true},
		{name: "space required", in: usecase.CreateInput{Label: "a"}, want: usecase.ErrSpaceRequired},
		{name: "label required", in: usecase.CreateInput{Space: spaceID, Label: "   "}, want: usecase.ErrLabelRequired},
		{name: "index negative", in: usecase.CreateInput{Space: spaceID, Label: "a", Index: -1}, want: usecase.ErrIndexInvalid},
		{name: "flow refuses", in: in, fail: errBoom, want: errBoom, wantLabel: "Notes"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestCreate_FolderMissingAfterCreate(t *testing.T) {
	w := newWorld(nil, nil)
	w.creates.omit = true

	_, err := w.usecase().Writer.Create(context.Background(), usecase.CreateInput{Space: spaceID, ID: "x", Label: "a"})

	require.Error(t, err)
}

type renameCase struct {
	name         string
	id           string
	label        string
	renameAction string
	wantRenamed  []string
	wantValues   []string
	wantErr      error
}

func (c renameCase) run(
	t *testing.T,
) {
	w := newWorld([]domainfolder.Folder{ownedFolder(), userFolder("group", "")}, nil)
	w.extensions.renameAction = c.renameAction

	err := w.usecase().Writer.Rename(context.Background(), spaceID, c.id, c.label)

	expect(t, err, c.wantErr)
	assert.Equal(t, c.wantRenamed, w.repo.renamed)
	assert.Equal(t, c.wantValues, handedValues(w.extensions.calls))
}

func handedValues(
	calls []actionCall,
) (
	values []string,
) {
	for _, call := range calls {
		values = append(values, call.action+" "+call.values)
	}
	return values
}

func TestRename(t *testing.T) {
	tests := []renameCase{
		{name: "user folder renames in place", id: "group", label: " Docs ", wantRenamed: []string{"group=Docs"}},
		{
			name: "owned folder goes to the owner's rename action", id: "repo", label: "Docs", renameAction: "git.rename",
			wantValues: []string{`git.rename {"name":"Docs"}`},
		},
		{name: "owned folder with no declared rename is not offered", id: "repo", label: "Docs", wantErr: structure.ErrRenameNotOffered},
		{name: "blank label", id: "group", label: "  ", wantErr: usecase.ErrLabelRequired},
		{name: "id required", label: "Docs", wantErr: usecase.ErrIDRequired},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestRename_SpaceRequired(t *testing.T) {
	w := newWorld(nil, nil)

	err := w.usecase().Writer.Rename(context.Background(), "", "group", "Docs")

	require.ErrorIs(t, err, usecase.ErrSpaceRequired)
}

type moveCase struct {
	name string
	in   usecase.MoveInput
	fail error
	want error
	sent []structure.MoveFolderRequest
}

func (c moveCase) run(
	t *testing.T,
) {
	w := newWorld(nil, nil)
	w.moves.err = c.fail

	err := w.usecase().Arranger.Move(context.Background(), c.in)

	expect(t, err, c.want)
	assert.Equal(t, c.sent, w.moves.requests)
}

func TestMove(t *testing.T) {
	asked := structure.MoveFolderRequest{Space: spaceID, ID: "a", Parent: "b", Index: 3}
	tests := []moveCase{
		{name: "moves", in: usecase.MoveInput{Space: spaceID, ID: "a", Parent: "b", Index: 3}, sent: []structure.MoveFolderRequest{asked}},
		{name: "space required", in: usecase.MoveInput{ID: "a"}, want: usecase.ErrSpaceRequired},
		{name: "id required", in: usecase.MoveInput{Space: spaceID}, want: usecase.ErrIDRequired},
		{name: "index negative", in: usecase.MoveInput{Space: spaceID, ID: "a", Index: -2}, want: usecase.ErrIndexInvalid},
		{
			name: "flow refuses", in: usecase.MoveInput{Space: spaceID, ID: "a"}, fail: errBoom, want: errBoom,
			sent: []structure.MoveFolderRequest{{Space: spaceID, ID: "a"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

type deleteCase struct {
	name        string
	space       string
	id          string
	wantDeleted []string
	wantErr     error
}

func (c deleteCase) run(
	t *testing.T,
) {
	w := newWorld([]domainfolder.Folder{ownedFolder(), userFolder("group", "")}, nil)

	err := w.usecase().Arranger.Delete(context.Background(), c.space, c.id)

	expect(t, err, c.wantErr)
	assert.Equal(t, c.wantDeleted, w.repo.deleted)
}

func TestDelete(t *testing.T) {
	tests := []deleteCase{
		{name: "user folder is deleted", space: spaceID, id: "group", wantDeleted: []string{"group"}},
		{name: "owned folder is never deleted", space: spaceID, id: "repo", wantErr: structure.ErrOwnedFolder},
		{name: "space required", id: "group", wantErr: usecase.ErrSpaceRequired},
		{name: "id required", space: spaceID, wantErr: usecase.ErrIDRequired},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func catalogueOn() registry.Catalogue {
	return registry.Catalogue{Interfaces: []registry.Provision{{Provider: gitOwner, Available: true}}}
}
