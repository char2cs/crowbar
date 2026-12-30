package document_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	access "github.com/char2cs/crowbar/api/internal/app/access/document"
	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
	"github.com/char2cs/crowbar/api/internal/app/model/fileview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

const (
	threadID = "t1"
	owner    = "git"
	spaceID  = "s1"
	folder   = "wt"
	rel      = "a/b.txt"
	text     = "hello"
	encoding = "utf-8"
	root     = "/work/tree"
	dirMode  = 0o755
	fileMode = 0o600
)

var errBoom = errors.New("boom")

type fakeFolders struct {
	place folderplace.Document
	err   error
}

func (f fakeFolders) RowPlace(
	_ context.Context,
	_ string,
) (
	place folderplace.Document,
	err error,
) {
	return f.place, f.err
}

func (f fakeFolders) Place(
	_ context.Context,
	_ string,
) (
	place folderplace.Document,
	err error,
) {
	return f.place, f.err
}

type fakeConstraints struct {
	rules []ignore.Rule
	err   error
	asked []string
}

func (f *fakeConstraints) Constraints(
	_ context.Context,
	extension string,
	folderKey string,
) (
	rules []ignore.Rule,
	err error,
) {
	f.asked = append(f.asked, extension+"/"+folderKey)
	return f.rules, f.err
}

type fakeSpaces map[string]string

func (f fakeSpaces) Get(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	found, ok := f[id]
	if !ok {
		return space.Space{}, problem.ErrNotFound
	}
	return space.Space{ID: id, Root: found}, nil
}

type fakeStore struct {
	read     workbench.Content
	readErr  error
	writeErr error
	reads    []string
	writes   []string
}

func (f *fakeStore) ReadContent(
	root string,
	path string,
) (
	content workbench.Content,
	err error,
) {
	f.reads = append(f.reads, root+"|"+path)
	return f.read, f.readErr
}

func (f *fakeStore) WriteContent(
	_ context.Context,
	root string,
	path string,
	change workbench.Replacement,
) (
	string,
	error,
) {
	f.writes = append(f.writes, root+"|"+path+"|"+change.Content+"|"+change.Encoding)
	return "", f.writeErr
}

func (f *fakeStore) ReadHostContent(
	absPath string,
) (
	content workbench.Content,
	err error,
) {
	f.reads = append(f.reads, "host|"+absPath)
	return f.read, f.readErr
}

func (f *fakeStore) WriteHostContent(
	_ context.Context,
	absPath string,
	change workbench.Replacement,
) (
	string,
	error,
) {
	f.writes = append(f.writes, "host|"+absPath+"|"+change.Content+"|"+change.Encoding)
	return "", f.writeErr
}

type rig struct {
	service     access.Access
	store       *fakeStore
	constraints *fakeConstraints
	state       string
	dir         string
}

func newRig(
	t *testing.T,
	place folderplace.Document,
	folderErr error,
) rig {
	t.Helper()
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	require.NoError(t, os.Mkdir(state, dirMode))
	store := &fakeStore{read: workbench.Content{Content: text, Encoding: encoding}}
	constraints := &fakeConstraints{}
	service := access.New(fakeFolders{place: place, err: folderErr}, constraints, store, store, fakeSpaces{}, state)
	return rig{service: service, store: store, constraints: constraints, state: state, dir: dir}
}

func ownedPlace() folderplace.Document {
	return folderplace.Document{Root: root, Owner: owner, FolderKey: folder}
}

func TestService_ReadWorkspace(
	t *testing.T,
) {
	r := newRig(t, ownedPlace(), nil)

	doc, err := r.service.Read(context.Background(), documentview.Ref{ThreadID: threadID, Path: rel}, documentview.TransportRemote)

	require.NoError(t, err)
	assert.Equal(t, documentview.Document{
		Ref:      documentview.Ref{Authority: documentview.AuthorityWorkspace, ThreadID: threadID, Path: rel},
		Content:  text,
		Encoding: encoding,
	}, doc)
	assert.Equal(t, []string{root + "|" + rel}, r.store.reads)
}

func TestService_ReadFailures(
	t *testing.T,
) {
	t.Run("place error", func(t *testing.T) {
		r := newRig(t, folderplace.Document{}, errBoom)
		_, err := r.service.Read(context.Background(), documentview.Ref{ThreadID: threadID, Path: rel}, documentview.TransportRemote)
		require.ErrorIs(t, err, errBoom)
	})
	t.Run("read error", func(t *testing.T) {
		r := newRig(t, ownedPlace(), nil)
		r.store.readErr = errBoom
		_, err := r.service.Read(context.Background(), documentview.Ref{ThreadID: threadID, Path: rel}, documentview.TransportRemote)
		require.ErrorIs(t, err, errBoom)
	})
	t.Run("host read error", func(t *testing.T) {
		r := newRig(t, ownedPlace(), nil)
		r.store.readErr = errBoom
		_, err := r.service.Read(context.Background(), documentview.Ref{Path: filepath.Join(r.dir, "f.txt")}, documentview.TransportLocal)
		require.ErrorIs(t, err, errBoom)
	})
}

func TestService_ReadHost(
	t *testing.T,
) {
	r := newRig(t, ownedPlace(), nil)
	path := filepath.Join(r.dir, "f.txt")
	doc, err := r.service.Read(context.Background(), documentview.Ref{Path: path}, documentview.TransportLocal)

	require.NoError(t, err)
	assert.Equal(t, documentview.AuthorityHost, doc.Ref.Authority)
	assert.Equal(t, text, doc.Content)
	require.Len(t, r.store.reads, 1)
	assert.Equal(t, "host|"+doc.Ref.Path, r.store.reads[0])
}

func TestService_ResolveRefusals(
	t *testing.T,
) {
	r := newRig(t, ownedPlace(), nil)
	tests := []struct {
		name      string
		ref       documentview.Ref
		transport documentview.Transport
		want      error
	}{
		{"relative without thread", documentview.Ref{Path: rel}, documentview.TransportLocal, problem.ErrInvalidArgument},
		{"remote host path", documentview.Ref{Path: filepath.Join(r.dir, "f.txt")}, documentview.TransportRemote, access.ErrHostNeedsLocalTransport},
		{"daemon state", documentview.Ref{Path: filepath.Join(r.state, "db")}, documentview.TransportLocal, access.ErrDaemonState},
		{"daemon state over remote", documentview.Ref{Path: filepath.Join(r.state, "db")}, documentview.TransportRemote, access.ErrDaemonState},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := r.service.Read(context.Background(), tt.ref, tt.transport)
			require.ErrorIs(t, err, tt.want)
			_, err = r.service.Write(context.Background(), tt.ref, documentview.Change{Content: text, Encoding: encoding}, tt.transport)
			require.ErrorIs(t, err, tt.want)
		})
	}
	assert.Empty(t, r.store.reads)
	assert.Empty(t, r.store.writes)
}

func TestService_WriteWorkspace(
	t *testing.T,
) {
	tests := []struct {
		name  string
		place folderplace.Document
		rules []ignore.Rule
	}{
		{name: "unowned folder", place: folderplace.Document{Root: root}},
		{name: "owned without rules", place: ownedPlace()},
		{name: "owned with unrelated rules", place: ownedPlace(), rules: []ignore.Rule{
			{On: "move", Effect: "deny", Reason: "no"},
			{On: "file-write", Effect: "run", Reason: "no"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, tt.place, nil)
			r.constraints.rules = tt.rules

			written, err := r.service.Write(context.Background(), documentview.Ref{ThreadID: threadID, Path: rel}, documentview.Change{Content: text, Encoding: encoding}, documentview.TransportRemote)

			require.NoError(t, err)
			assert.Equal(t, documentview.Ref{Authority: documentview.AuthorityWorkspace, ThreadID: threadID, Path: rel}, written.Ref)
			assert.Equal(t, []string{root + "|" + rel + "|" + text + "|" + encoding}, r.store.writes)
		})
	}
}

func TestService_WriteWorkspaceFailures(
	t *testing.T,
) {
	tests := []struct {
		name     string
		rules    []ignore.Rule
		ruleErr  error
		writeErr error
		want     error
		written  int
	}{
		{name: "file-write deny", rules: []ignore.Rule{{On: "file-write", Effect: "deny", Reason: "locked"}}, want: fileview.ErrRefused},
		{name: "constraints error", ruleErr: errBoom, want: errBoom},
		{name: "store error", writeErr: errBoom, want: errBoom, written: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, ownedPlace(), nil)
			r.constraints.rules = tt.rules
			r.constraints.err = tt.ruleErr
			r.store.writeErr = tt.writeErr

			written, err := r.service.Write(context.Background(), documentview.Ref{ThreadID: threadID, Path: rel}, documentview.Change{Content: text, Encoding: encoding}, documentview.TransportRemote)

			require.ErrorIs(t, err, tt.want)
			assert.Equal(t, documentview.Revision{}, written)
			assert.Len(t, r.store.writes, tt.written)
		})
	}
}

func TestService_WritePlaceError(
	t *testing.T,
) {
	r := newRig(t, folderplace.Document{}, errBoom)

	_, err := r.service.Write(context.Background(), documentview.Ref{ThreadID: threadID, Path: rel}, documentview.Change{Content: text, Encoding: encoding}, documentview.TransportRemote)

	require.ErrorIs(t, err, errBoom)
	assert.Empty(t, r.store.writes)
}

func TestService_WriteHostIgnoresConstraints(
	t *testing.T,
) {
	r := newRig(t, ownedPlace(), nil)
	r.constraints.rules = []ignore.Rule{{On: "file-write", Effect: "deny", Reason: "locked"}}
	path := filepath.Join(r.dir, "f.txt")

	written, err := r.service.Write(context.Background(), documentview.Ref{Path: path}, documentview.Change{Content: text, Encoding: encoding}, documentview.TransportLocal)

	require.NoError(t, err)
	assert.Equal(t, documentview.AuthorityHost, written.Ref.Authority)
	assert.Empty(t, r.constraints.asked)
	assert.Equal(t, []string{"host|" + written.Ref.Path + "|" + text + "|" + encoding}, r.store.writes)

	r.store.writeErr = errBoom
	_, err = r.service.Write(context.Background(), documentview.Ref{Path: path}, documentview.Change{Content: text, Encoding: encoding}, documentview.TransportLocal)
	require.ErrorIs(t, err, errBoom)
}

func TestService_Host(
	t *testing.T,
) {
	r := newRig(t, ownedPlace(), nil)
	target := filepath.Join(r.dir, "real")
	require.NoError(t, os.Mkdir(target, dirMode))
	canon, err := filepath.EvalSymlinks(target)
	require.NoError(t, err)

	ref, err := r.service.Host(canon, documentview.TransportLocal)

	require.NoError(t, err)
	assert.Equal(t, documentview.Ref{Authority: documentview.AuthorityHost, Path: canon}, ref)
}

func TestService_HostRefusals(
	t *testing.T,
) {
	r := newRig(t, ownedPlace(), nil)
	link := filepath.Join(r.dir, "link")
	target := filepath.Join(r.dir, "real")
	require.NoError(t, os.Mkdir(target, dirMode))
	require.NoError(t, os.Symlink(target, link))
	canon, err := filepath.EvalSymlinks(target)
	require.NoError(t, err)
	tests := []struct {
		name      string
		path      string
		transport documentview.Transport
		want      error
	}{
		{"symlinked path is not canonical", link, documentview.TransportLocal, problem.ErrInvalidArgument},
		{"relative path", rel, documentview.TransportLocal, problem.ErrInvalidArgument},
		{"remote", canon, documentview.TransportRemote, access.ErrHostNeedsLocalTransport},
		{"daemon state", filepath.Join(r.state, "x"), documentview.TransportLocal, access.ErrDaemonState},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := r.service.Host(tt.path, tt.transport)
			require.ErrorIs(t, err, tt.want)
		})
	}
}

var _ stream.DocAdmitter = access.Access(nil)

func TestService_Admit(
	t *testing.T,
) {
	r := newRig(t, ownedPlace(), nil)
	target := filepath.Join(r.dir, "real")
	require.NoError(t, os.Mkdir(target, dirMode))
	canon, err := filepath.EvalSymlinks(target)
	require.NoError(t, err)
	local := &net.UnixAddr{Name: "s", Net: "unix"}
	remote := &net.TCPAddr{}
	tests := []struct {
		name string
		addr net.Addr
		path string
		want error
	}{
		{"a canonical host path over the local socket", local, canon, nil},
		{"a remote caller", remote, canon, access.ErrHostNeedsLocalTransport},
		{"the daemon's own state", local, filepath.Join(r.state, "x"), access.ErrDaemonState},
		{"a relative path", local, rel, problem.ErrInvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.WithValue(t.Context(), http.LocalAddrContextKey, tt.addr)

			require.ErrorIs(t, r.service.Admit(ctx, tt.path), tt.want)
		})
	}
}

type spaceRig struct {
	service     access.Access
	constraints *fakeConstraints
	root        string
	state       string
}

func newSpaceRig(
	t *testing.T,
) spaceRig {
	t.Helper()
	dir := t.TempDir()
	rootDir := filepath.Join(dir, "space")
	state := filepath.Join(rootDir, "state")
	outside := filepath.Join(dir, "outside")
	for _, made := range []string{rootDir, state, outside, filepath.Join(rootDir, "a")} {
		require.NoError(t, os.Mkdir(made, dirMode))
	}
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, rel), []byte(text), fileMode))
	require.NoError(t, os.WriteFile(filepath.Join(state, "db"), []byte(text), fileMode))
	require.NoError(t, os.WriteFile(filepath.Join(outside, "secret"), []byte(text), fileMode))
	require.NoError(t, os.Symlink(outside, filepath.Join(rootDir, "out")))
	require.NoError(t, os.Symlink(filepath.Join(outside, "new"), filepath.Join(rootDir, "dangling")))
	require.NoError(t, os.Symlink(state, filepath.Join(rootDir, "inward")))
	require.NoError(t, os.Symlink(filepath.Join(state, "new"), filepath.Join(rootDir, "stateward")))
	files := workbench.New(nil)
	constraints := &fakeConstraints{rules: []ignore.Rule{{On: "file-write", Effect: "deny", Reason: "locked"}}}
	service := access.New(fakeFolders{err: errBoom}, constraints, files, files, fakeSpaces{spaceID: rootDir}, state)
	return spaceRig{service: service, constraints: constraints, root: rootDir, state: state}
}

func TestService_SpaceReadAndWrite(
	t *testing.T,
) {
	r := newSpaceRig(t)
	target := documentview.Ref{SpaceID: spaceID, Path: rel}
	want := documentview.Ref{Authority: documentview.AuthorityWorkspace, SpaceID: spaceID, Path: rel}

	doc, err := r.service.Read(context.Background(), target, documentview.TransportRemote)
	require.NoError(t, err)
	assert.Equal(t, want, doc.Ref)
	assert.Equal(t, text, doc.Content)

	written, err := r.service.Write(context.Background(), target, documentview.Change{Content: "changed"}, documentview.TransportRemote)
	require.NoError(t, err)
	assert.Equal(t, want, written.Ref)
	onDisk, err := os.ReadFile(filepath.Join(r.root, rel))
	require.NoError(t, err)
	assert.Equal(t, "changed", string(onDisk))
	assert.Empty(t, r.constraints.asked)
}

func TestService_SpaceRefusals(
	t *testing.T,
) {
	r := newSpaceRig(t)
	tests := []struct {
		name string
		ref  documentview.Ref
		want error
	}{
		{"traversal", documentview.Ref{SpaceID: spaceID, Path: "../outside/secret"}, workbench.ErrPathEscapesWorkspace},
		{"absolute", documentview.Ref{SpaceID: spaceID, Path: filepath.Join(r.root, rel)}, workbench.ErrPathEscapesWorkspace},
		{"symlink escape", documentview.Ref{SpaceID: spaceID, Path: "out/secret"}, workbench.ErrPathEscapesWorkspace},
		{"state root", documentview.Ref{SpaceID: spaceID, Path: "state/db"}, access.ErrDaemonState},
		{"state root itself", documentview.Ref{SpaceID: spaceID, Path: "state"}, access.ErrDaemonState},
		{"a new file in the state root", documentview.Ref{SpaceID: spaceID, Path: "state/new"}, access.ErrDaemonState},
		{"a link into the state root", documentview.Ref{SpaceID: spaceID, Path: "inward/db"}, access.ErrDaemonState},
		{"unknown space", documentview.Ref{SpaceID: "gone", Path: rel}, problem.ErrNotFound},
		{"both ids", documentview.Ref{ThreadID: threadID, SpaceID: spaceID, Path: rel}, problem.ErrInvalidArgument},
		{"a row and a thread", documentview.Ref{ThreadID: threadID, FolderID: "r1", Path: rel}, problem.ErrInvalidArgument},
		{"a row and a space", documentview.Ref{SpaceID: spaceID, FolderID: "r1", Path: rel}, problem.ErrInvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := r.service.Read(context.Background(), tt.ref, documentview.TransportRemote)
			require.ErrorIs(t, err, tt.want)
			_, err = r.service.Write(context.Background(), tt.ref, documentview.Change{Content: "changed"}, documentview.TransportRemote)
			require.ErrorIs(t, err, tt.want)
		})
	}
	for _, link := range []string{"dangling", "stateward"} {
		_, err := r.service.Write(context.Background(), documentview.Ref{SpaceID: spaceID, Path: link}, documentview.Change{Content: "changed"}, documentview.TransportRemote)

		require.ErrorIs(t, err, workbench.ErrDanglingSymlink, link)
	}
	assert.NoFileExists(t, filepath.Join(r.state, "new"))
}

func TestService_RowReadAndWrite(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, rel), []byte(text), 0o600))
	files := workbench.New(nil)
	t.Cleanup(files.Close)
	constraints := &fakeConstraints{}
	folders := fakeFolders{place: folderplace.Document{Root: root, Owner: "git", FolderKey: "k"}}
	service := access.New(folders, constraints, files, files, fakeSpaces{}, t.TempDir())
	target := documentview.Ref{FolderID: "r1", Path: rel}

	doc, err := service.Read(t.Context(), target, documentview.TransportRemote)
	require.NoError(t, err)
	_, err = service.Write(t.Context(), target, documentview.Change{Content: "changed"}, documentview.TransportRemote)
	require.NoError(t, err)

	assert.Equal(t, text, doc.Content)
	assert.Equal(t, "r1", doc.Ref.FolderID)
	onDisk, err := os.ReadFile(filepath.Join(root, rel))
	require.NoError(t, err)
	assert.Equal(t, "changed", string(onDisk))
	assert.Equal(t, []string{"git/k"}, constraints.asked)
}

func TestService_ARowThatCannotBePlacedFails(t *testing.T) {
	service := access.New(fakeFolders{err: errBoom}, &fakeConstraints{}, nil, nil, fakeSpaces{}, t.TempDir())
	target := documentview.Ref{FolderID: "r1", Path: rel}

	_, readErr := service.Read(t.Context(), target, documentview.TransportRemote)
	_, writeErr := service.Write(t.Context(), target, documentview.Change{}, documentview.TransportRemote)

	require.ErrorIs(t, readErr, errBoom)
	require.ErrorIs(t, writeErr, errBoom)
}
