package extui_test

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	gitID       = domain.ExtensionID("git")
	otherID     = domain.ExtensionID("notes")
	indexPage   = "index.html"
	indexDigest = "sha256-index"
)

var errBoom = errors.New("boom")

type fakeBundles struct {
	dir       string
	digests   map[string]string
	digestErr error
	openErr   error
}

func (f *fakeBundles) Open(
	_ domain.ExtensionID,
	rel string,
) (
	*os.File,
	error,
) {
	if f.openErr != nil {
		return nil, f.openErr
	}
	return os.Open(filepath.Join(f.dir, rel))
}

func (f *fakeBundles) UIDigest(
	_ domain.ExtensionID,
) (
	map[string]string,
	error,
) {
	return f.digests, f.digestErr
}

type actionCall struct {
	id     domain.ExtensionID
	action string
	origin domain.Origin
	call   extension.CallContext
	values string
}

type fakeActions struct {
	result wittypes.ActionResult
	err    error
	calls  []actionCall
}

func (f *fakeActions) Action(
	_ context.Context,
	id domain.ExtensionID,
	action string,
	origin domain.Origin,
	call extension.CallContext,
	values string,
) (
	wittypes.ActionResult,
	error,
) {
	f.calls = append(f.calls, actionCall{id: id, action: action, origin: origin, call: call, values: values})
	return f.result, f.err
}

type fakePresence struct {
	names map[domain.ExtensionID]string
	off   map[domain.ExtensionID]bool
	held  map[string]bool
}

func (f fakePresence) HeldAction(
	_ domain.ExtensionID,
	action string,
) bool {
	return f.held[action]
}

type fakeHolds struct {
	err  error
	reqs []operation.HoldRequest
}

func (f *fakeHolds) Hold(
	_ context.Context,
	req operation.HoldRequest,
) error {
	f.reqs = append(f.reqs, req)
	return f.err
}

func (f fakePresence) Display(
	id domain.ExtensionID,
) (
	string,
	bool,
) {
	return f.names[id], !f.off[id]
}

type fakeSpaces struct {
	err error
}

func (f fakeSpaces) Get(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return space.Space{ID: id, Root: "/work/" + id}, f.err
}

type fakeFolders struct {
	err error
}

func (f fakeFolders) Folder(
	_ context.Context,
	space string,
	id string,
) (
	folder.Folder,
	bool,
	error,
) {
	owners := map[string]folder.Owner{"owned": folder.ExtensionOwner(gitID), "foreign": folder.ExtensionOwner(otherID), "user": folder.UserOwner()}
	owner, known := owners[id]
	return folder.Restore(folder.Folder{ID: id, Space: space, OwnerKey: "worktree-a", Path: "/work/worktree-a"}, owner, ""), known, f.err
}

type rig struct {
	bundles *fakeBundles
	actions *fakeActions
	holds   *fakeHolds
	access  *extui.Access
}

func newRig(
	t *testing.T,
	off ...domain.ExtensionID,
) *rig {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, indexPage), []byte("<html></html>"), 0o600))
	bundles := &fakeBundles{dir: dir, digests: map[string]string{"ui/" + indexPage: indexDigest}}
	actions := &fakeActions{result: wittypes.ActionResult{Value: `{"ok":true}`}}
	offSet := map[domain.ExtensionID]bool{}
	for _, id := range off {
		offSet[id] = true
	}
	presence := fakePresence{names: map[domain.ExtensionID]string{gitID: "Git"}, off: offSet, held: map[string]bool{"git.discard": true}}
	holds := &fakeHolds{}
	return &rig{bundles: bundles, actions: actions, holds: holds, access: extui.New(bundles, actions, presence, fakeSpaces{}, fakeFolders{}, holds)}
}

type fileCase struct {
	name    string
	id      domain.ExtensionID
	off     []domain.ExtensionID
	rel     string
	mutate  func(*fakeBundles)
	wantErr string
	code    problem.Code
}

func TestFile(t *testing.T) {
	cases := []fileCase{
		{name: "served at its manifest digest", id: gitID, rel: indexPage},
		{name: "refused when off", id: gitID, off: []domain.ExtensionID{gitID}, rel: indexPage, wantErr: "Git is off", code: problem.Unavailable},
		{name: "off without a name shows the id", id: otherID, off: []domain.ExtensionID{otherID}, rel: indexPage, wantErr: "notes is off", code: problem.Unavailable},
		{name: "file absent from the manifest", id: gitID, rel: "other.js", wantErr: "not in the manifest", code: problem.NotFound},
		{
			name:    "digest read fails",
			id:      gitID,
			rel:     indexPage,
			mutate:  func(b *fakeBundles) { b.digestErr = errBoom },
			wantErr: "boom",
			code:    problem.Internal,
		},
		{
			name:    "open fails",
			id:      gitID,
			rel:     indexPage,
			mutate:  func(b *fakeBundles) { b.openErr = errBoom },
			wantErr: "boom",
			code:    problem.Internal,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { runFileCase(t, tc) })
	}
}

func runFileCase(
	t *testing.T,
	tc fileCase,
) {
	t.Helper()
	r := newRig(t, tc.off...)
	if tc.mutate != nil {
		tc.mutate(r.bundles)
	}
	file, err := r.access.File(tc.id, tc.rel)
	if tc.wantErr != "" {
		requireProblem(t, err, tc.wantErr, tc.code)
		return
	}
	requireIndexFile(t, file, err)
}

func requireProblem(
	t *testing.T,
	err error,
	wantErr string,
	code problem.Code,
) {
	t.Helper()
	require.ErrorContains(t, err, wantErr)
	assert.Equal(t, code, problem.CodeOf(err))
}

func requireIndexFile(
	t *testing.T,
	file extui.File,
	err error,
) {
	t.Helper()
	require.NoError(t, err)
	body, readErr := io.ReadAll(file.Body)
	require.NoError(t, readErr)
	require.NoError(t, file.Body.Close())
	assert.Equal(t, "<html></html>", string(body))
	assert.Equal(t, int64(len(body)), file.Size)
	assert.Equal(t, indexDigest, file.Digest)
}
