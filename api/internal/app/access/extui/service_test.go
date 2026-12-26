package extui_test

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/app/model/extuiview"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	gitID       = extension.ID("git")
	otherID     = extension.ID("notes")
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
	_ extension.ID,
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
	_ extension.ID,
) (
	map[string]string,
	error,
) {
	return f.digests, f.digestErr
}

type actionCall struct {
	id     extension.ID
	action string
	origin event.Origin
	call   shape.CallContext
	values string
}

type fakeActions struct {
	result wittypes.ActionResult
	err    error
	calls  []actionCall
	held   map[string]bool
}

func (f *fakeActions) Action(
	_ context.Context,
	id extension.ID,
	action string,
	origin event.Origin,
	sent shape.CallContext,
	values string,
) (
	wittypes.ActionResult,
	error,
) {
	f.calls = append(f.calls, actionCall{id: id, action: action, origin: origin, call: sent, values: values})
	return f.result, f.err
}

type fakePresence struct {
	names map[extension.ID]string
	off   map[extension.ID]bool
}

func (f *fakeActions) HeldAction(
	_ extension.ID,
	action string,
) bool {
	return f.held[action]
}

type fakeHolds struct {
	err  error
	reqs []call.HoldRequest
}

func (f *fakeHolds) Hold(
	_ context.Context,
	req call.HoldRequest,
) error {
	f.reqs = append(f.reqs, req)
	return f.err
}

func (f fakePresence) Display(
	id extension.ID,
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
	held string,
	id string,
) (
	folder.Folder,
	bool,
	error,
) {
	owners := map[string]folder.Owner{"owned": folder.ExtensionOwner(gitID), "foreign": folder.ExtensionOwner(otherID), "user": folder.UserOwner()}
	owner, known := owners[id]
	return folder.Restore(folder.Folder{ID: id, Space: held, OwnerKey: "worktree-a", Path: "/work/worktree-a"}, owner, ""), known, f.err
}

func (f fakeFolders) Placement(
	context.Context,
	string,
	thread.ID,
) (
	folder.Placement,
	bool,
	error,
) {
	return folder.Placement{}, false, f.err
}

type placedFolders struct {
	held      map[string]folder.Folder
	threads   map[thread.ID]folder.Placement
	threadErr error
	read      *[]string
}

func (p placedFolders) Folder(
	_ context.Context,
	_ string,
	id string,
) (
	folder.Folder,
	bool,
	error,
) {
	*p.read = append(*p.read, id)
	held, found := p.held[id]
	return held, found, nil
}

func (p placedFolders) Placement(
	_ context.Context,
	_ string,
	id thread.ID,
) (
	folder.Placement,
	bool,
	error,
) {
	at, found := p.threads[id]
	return at, found, p.threadErr
}

type rig struct {
	bundles *fakeBundles
	actions *fakeActions
	holds   *fakeHolds
	access  extui.Access
}

func newRig(
	t *testing.T,
	off ...extension.ID,
) *rig {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, indexPage), []byte("<html></html>"), 0o600))
	bundles := &fakeBundles{dir: dir, digests: map[string]string{"ui/" + indexPage: indexDigest}}
	actions := &fakeActions{result: wittypes.ActionResult{Value: `{"ok":true}`}, held: map[string]bool{"git.discard": true}}
	offSet := map[extension.ID]bool{}
	for _, id := range off {
		offSet[id] = true
	}
	presence := fakePresence{names: map[extension.ID]string{gitID: "Git"}, off: offSet}
	holds := &fakeHolds{}
	return &rig{bundles: bundles, actions: actions, holds: holds, access: extui.New(bundles, actions, presence, fakeSpaces{}, fakeFolders{}, holds)}
}

type fileCase struct {
	name    string
	id      extension.ID
	off     []extension.ID
	rel     string
	mutate  func(*fakeBundles)
	wantErr string
	code    problem.Code
}

func TestFile(t *testing.T) {
	cases := []fileCase{
		{name: "served at its manifest digest", id: gitID, rel: indexPage},
		{name: "refused when off", id: gitID, off: []extension.ID{gitID}, rel: indexPage, wantErr: "Git is off", code: problem.Unavailable},
		{name: "off without a name shows the id", id: otherID, off: []extension.ID{otherID}, rel: indexPage, wantErr: "notes is off", code: problem.Unavailable},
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
	file extuiview.File,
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
