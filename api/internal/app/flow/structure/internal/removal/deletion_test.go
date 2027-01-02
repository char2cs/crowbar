package removal_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	spaceID  = "s1"
	gitOwner = domainextension.ID("git")
)

var errBoom = errors.New("boom")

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

func ownedFixture(
	id string,
	parent string,
) domainfolder.Folder {
	return domainfolder.Restore(
		domainfolder.Folder{ID: id, Space: spaceID, Parent: parent},
		domainfolder.ExtensionOwner(gitOwner),
		"",
	)
}

type deleteFolders struct {
	snapshot  folder.Snapshot
	err       error
	deleteErr error
	deleted   []string
}

func (f *deleteFolders) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	return f.snapshot, f.err
}

func (f *deleteFolders) Delete(
	_ context.Context,
	_ string,
	id string,
	_ threadview.Working,
) (
	tree.Tree,
	error,
) {
	f.deleted = append(f.deleted, id)
	return tree.Tree{}, f.deleteErr
}

type deleteThreads struct {
	states    map[string]string
	stateErr  error
	deleteErr error
	deleted   []string
	cascade   map[string][]string
}

func (t *deleteThreads) State(
	_ context.Context,
	id string,
) (
	string,
	error,
) {
	return t.states[id], t.stateErr
}

func (t *deleteThreads) Delete(
	_ context.Context,
	id string,
) (
	[]string,
	error,
) {
	t.deleted = append(t.deleted, id)
	if t.deleteErr != nil {
		return nil, t.deleteErr
	}
	return append([]string{id}, t.cascade[id]...), nil
}

type deleteCase struct {
	name        string
	target      string
	states      map[string]string
	foldersErr  error
	stateErr    error
	threadErr   error
	deleteErr   error
	wantErr     error
	wantFolders []string
	wantThreads []string
}

func place(
	folderID string,
	parentThread string,
) domainfolder.Placement {
	return domainfolder.Placement{Folder: folderID, ParentThread: thread.ID(parentThread)}
}

func deleteTree() tree.Tree {
	folders := []domainfolder.Folder{user("home", ""), user("inner", "home"), ownedFixture("repo", "")}
	placements := map[thread.ID]domainfolder.Placement{
		"a": place("home", ""),
		"b": place("inner", ""),
		"c": place("", "a"),
		"d": place("repo", ""),
	}
	return tree.Load(spaceID, folders, placements)
}

func runDeleteCase(
	t *testing.T,
	tt deleteCase,
) {
	t.Helper()
	held := &deleteFolders{
		snapshot:  folder.Snapshot{Tree: deleteTree()},
		err:       tt.foldersErr,
		deleteErr: tt.deleteErr,
	}
	threads := &deleteThreads{states: tt.states, stateErr: tt.stateErr, deleteErr: tt.threadErr}
	err := removal.New(held, threads, threads, &deleteRecord{}, &deleteRecord{}).Folder(context.Background(), request.Delete{Space: spaceID, ID: tt.target})
	if !errors.Is(err, tt.wantErr) {
		t.Fatalf("err = %v, want %v", err, tt.wantErr)
	}
	if !slices.Equal(held.deleted, tt.wantFolders) {
		t.Fatalf("folders deleted = %v, want %v", held.deleted, tt.wantFolders)
	}
	if !slices.Equal(threads.deleted, tt.wantThreads) {
		t.Fatalf("threads deleted = %v, want %v", threads.deleted, tt.wantThreads)
	}
}

func TestDeleteRemovesPendingThreadsBeforeTheFolder(t *testing.T) {
	runDeleteCase(t, deleteCase{
		name:        "pending then folder",
		target:      "home",
		states:      map[string]string{"a": "pending", "b": "ready", "c": "pending"},
		wantFolders: []string{"home"},
		wantThreads: []string{"a", "c"},
	})
}
