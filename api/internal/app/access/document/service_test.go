package document_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	access "github.com/char2cs/crowbar/api/internal/app/access/document"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

const (
	threadID = "t1"
	owner    = "git"
	folder   = "wt"
	rel      = "a/b.txt"
	text     = "hello"
	encoding = "utf-8"
	root     = "/work/tree"
	dirMode  = 0o755
)

var errBoom = errors.New("boom")

type fakeFolders struct {
	place access.Place
	err   error
}

func (f fakeFolders) Place(
	_ context.Context,
	_ string,
) (
	place access.Place,
	err error,
) {
	return f.place, f.err
}

type fakeConstraints struct {
	rules []access.Rule
	err   error
	asked []string
}

func (f *fakeConstraints) Constraints(
	_ context.Context,
	extension string,
	folderKey string,
) (
	rules []access.Rule,
	err error,
) {
	f.asked = append(f.asked, extension+"/"+folderKey)
	return f.rules, f.err
}

type fakeStore struct {
	read     workbench.FileContent
	readErr  error
	writeErr error
	reads    []string
	writes   []string
}

func (f *fakeStore) ReadContent(
	root string,
	path string,
) (
	content workbench.FileContent,
	err error,
) {
	f.reads = append(f.reads, root+"|"+path)
	return f.read, f.readErr
}

func (f *fakeStore) WriteContent(
	root string,
	path string,
	text string,
	encoding string,
) error {
	f.writes = append(f.writes, root+"|"+path+"|"+text+"|"+encoding)
	return f.writeErr
}

func (f *fakeStore) ReadHostContent(
	absPath string,
) (
	content workbench.FileContent,
	err error,
) {
	f.reads = append(f.reads, "host|"+absPath)
	return f.read, f.readErr
}

func (f *fakeStore) WriteHostContent(
	absPath string,
	text string,
	encoding string,
) error {
	f.writes = append(f.writes, "host|"+absPath+"|"+text+"|"+encoding)
	return f.writeErr
}

type rig struct {
	service     *access.Service
	store       *fakeStore
	constraints *fakeConstraints
	state       string
	dir         string
}

func newRig(
	t *testing.T,
	place access.Place,
	folderErr error,
) rig {
	t.Helper()
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	require.NoError(t, os.Mkdir(state, dirMode))
	store := &fakeStore{read: workbench.FileContent{Content: text, Encoding: encoding}}
	constraints := &fakeConstraints{}
	service := access.New(fakeFolders{place: place, err: folderErr}, constraints, store, store, state)
	return rig{service: service, store: store, constraints: constraints, state: state, dir: dir}
}

func ownedPlace() access.Place {
	return access.Place{Root: root, Owner: owner, FolderKey: folder}
}

func TestService_ReadWorkspace(
	t *testing.T,
) {
	r := newRig(t, ownedPlace(), nil)

	doc, err := r.service.Read(context.Background(), access.Ref{ThreadID: threadID, Path: rel}, access.TransportRemote)

	require.NoError(t, err)
	assert.Equal(t, access.Document{
		Ref:      access.Ref{Authority: access.AuthorityWorkspace, ThreadID: threadID, Path: rel},
		Content:  text,
		Encoding: encoding,
	}, doc)
	assert.Equal(t, []string{root + "|" + rel}, r.store.reads)
}

func TestService_ReadFailures(
	t *testing.T,
) {
	t.Run("place error", func(t *testing.T) {
		r := newRig(t, access.Place{}, errBoom)
		_, err := r.service.Read(context.Background(), access.Ref{ThreadID: threadID, Path: rel}, access.TransportRemote)
		require.ErrorIs(t, err, errBoom)
	})
	t.Run("read error", func(t *testing.T) {
		r := newRig(t, ownedPlace(), nil)
		r.store.readErr = errBoom
		_, err := r.service.Read(context.Background(), access.Ref{ThreadID: threadID, Path: rel}, access.TransportRemote)
		require.ErrorIs(t, err, errBoom)
	})
	t.Run("host read error", func(t *testing.T) {
		r := newRig(t, ownedPlace(), nil)
		r.store.readErr = errBoom
		_, err := r.service.Read(context.Background(), access.Ref{Path: filepath.Join(r.dir, "f.txt")}, access.TransportLocal)
		require.ErrorIs(t, err, errBoom)
	})
}

func TestService_ReadHost(
	t *testing.T,
) {
	r := newRig(t, ownedPlace(), nil)
	path := filepath.Join(r.dir, "f.txt")

	doc, err := r.service.Read(context.Background(), access.Ref{Path: path}, access.TransportLocal)

	require.NoError(t, err)
	assert.Equal(t, access.AuthorityHost, doc.Ref.Authority)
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
		ref       access.Ref
		transport access.Transport
		want      error
	}{
		{"relative without thread", access.Ref{Path: rel}, access.TransportLocal, problem.ErrInvalidArgument},
		{"remote host path", access.Ref{Path: filepath.Join(r.dir, "f.txt")}, access.TransportRemote, access.ErrHostNeedsLocalTransport},
		{"daemon state", access.Ref{Path: filepath.Join(r.state, "db")}, access.TransportLocal, access.ErrDaemonState},
		{"daemon state over remote", access.Ref{Path: filepath.Join(r.state, "db")}, access.TransportRemote, access.ErrDaemonState},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := r.service.Read(context.Background(), tt.ref, tt.transport)
			require.ErrorIs(t, err, tt.want)
			_, err = r.service.Write(context.Background(), tt.ref, text, encoding, tt.transport)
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
		place access.Place
		rules []access.Rule
	}{
		{name: "unowned folder", place: access.Place{Root: root}},
		{name: "owned without rules", place: ownedPlace()},
		{name: "owned with unrelated rules", place: ownedPlace(), rules: []access.Rule{
			{On: "move", Effect: "deny", Reason: "no"},
			{On: "file-write", Effect: "run", Reason: "no"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, tt.place, nil)
			r.constraints.rules = tt.rules

			ref, err := r.service.Write(context.Background(), access.Ref{ThreadID: threadID, Path: rel}, text, encoding, access.TransportRemote)

			require.NoError(t, err)
			assert.Equal(t, access.Ref{Authority: access.AuthorityWorkspace, ThreadID: threadID, Path: rel}, ref)
			assert.Equal(t, []string{root + "|" + rel + "|" + text + "|" + encoding}, r.store.writes)
		})
	}
}

func TestService_WriteWorkspaceFailures(
	t *testing.T,
) {
	tests := []struct {
		name     string
		rules    []access.Rule
		ruleErr  error
		writeErr error
		want     error
		written  int
	}{
		{name: "file-write deny", rules: []access.Rule{{On: "file-write", Effect: "deny", Reason: "locked"}}, want: access.ErrRefused},
		{name: "constraints error", ruleErr: errBoom, want: errBoom},
		{name: "store error", writeErr: errBoom, want: errBoom, written: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, ownedPlace(), nil)
			r.constraints.rules = tt.rules
			r.constraints.err = tt.ruleErr
			r.store.writeErr = tt.writeErr

			ref, err := r.service.Write(context.Background(), access.Ref{ThreadID: threadID, Path: rel}, text, encoding, access.TransportRemote)

			require.ErrorIs(t, err, tt.want)
			assert.Equal(t, access.Ref{}, ref)
			assert.Len(t, r.store.writes, tt.written)
		})
	}
}

func TestService_WritePlaceError(
	t *testing.T,
) {
	r := newRig(t, access.Place{}, errBoom)

	_, err := r.service.Write(context.Background(), access.Ref{ThreadID: threadID, Path: rel}, text, encoding, access.TransportRemote)

	require.ErrorIs(t, err, errBoom)
	assert.Empty(t, r.store.writes)
}

func TestService_WriteHostIgnoresConstraints(
	t *testing.T,
) {
	r := newRig(t, ownedPlace(), nil)
	r.constraints.rules = []access.Rule{{On: "file-write", Effect: "deny", Reason: "locked"}}
	path := filepath.Join(r.dir, "f.txt")

	ref, err := r.service.Write(context.Background(), access.Ref{Path: path}, text, encoding, access.TransportLocal)

	require.NoError(t, err)
	assert.Equal(t, access.AuthorityHost, ref.Authority)
	assert.Empty(t, r.constraints.asked)
	assert.Equal(t, []string{"host|" + ref.Path + "|" + text + "|" + encoding}, r.store.writes)

	r.store.writeErr = errBoom
	_, err = r.service.Write(context.Background(), access.Ref{Path: path}, text, encoding, access.TransportLocal)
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

	ref, err := r.service.Host(canon, access.TransportLocal)

	require.NoError(t, err)
	assert.Equal(t, access.Ref{Authority: access.AuthorityHost, Path: canon}, ref)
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
		transport access.Transport
		want      error
	}{
		{"symlinked path is not canonical", link, access.TransportLocal, problem.ErrInvalidArgument},
		{"relative path", rel, access.TransportLocal, problem.ErrInvalidArgument},
		{"remote", canon, access.TransportRemote, access.ErrHostNeedsLocalTransport},
		{"daemon state", filepath.Join(r.state, "x"), access.TransportLocal, access.ErrDaemonState},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := r.service.Host(tt.path, tt.transport)
			require.ErrorIs(t, err, tt.want)
		})
	}
}
