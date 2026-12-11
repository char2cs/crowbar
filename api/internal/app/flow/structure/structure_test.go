package structure_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	spaceID    = "s1"
	gitOwner   = domain.ExtensionID("git")
	lockReason = "Read-only: this branch is locked"
	folderRev  = 7
	folderSeq  = 11
	threadSeq  = 5
)

var errBoom = errors.New("boom")

type fakeFolders struct {
	snapshot folder.Snapshot
	err      error
}

func (f fakeFolders) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	return f.snapshot, f.err
}

type fakeThreads struct {
	records []agent.Thread
	offset  int64
	err     error
}

func (f fakeThreads) Snapshot(
	context.Context,
	string,
) (
	threads []agent.Thread,
	offset int64,
	err error,
) {
	return f.records, f.offset, f.err
}

type fakeExtensions struct {
	catalogue registry.Catalogue
	rules     map[string][]extension.ConstraintRule
	err       error
}

func (f fakeExtensions) Catalogue() registry.Catalogue {
	return f.catalogue
}

func (f fakeExtensions) Constraints(
	_ context.Context,
	_ domain.ExtensionID,
	folderID string,
) (
	rules []extension.ConstraintRule,
	err error,
) {
	return f.rules[folderID], f.err
}

type fakeOperations struct {
	targets []operation.Subject
	err     error
}

func (f fakeOperations) HiddenTargets(
	context.Context,
) (
	[]operation.Subject,
	error,
) {
	return f.targets, f.err
}

type world struct {
	folders    fakeFolders
	threads    fakeThreads
	extensions fakeExtensions
	operations fakeOperations
}

func (w world) tree(
	t *testing.T,
) (
	structure.ReadSnapshot,
	error,
) {
	t.Helper()
	return structure.New(w.folders, w.threads, w.extensions, w.operations).Tree(context.Background(), spaceID)
}

func owned(
	id string,
	parent string,
) domainfolder.Folder {
	return domainfolder.Restore(
		domainfolder.Folder{ID: id, Space: spaceID, Parent: parent},
		domainfolder.ExtensionOwner(gitOwner),
		"",
	)
}

func detached(
	id string,
) domainfolder.Folder {
	gone := owned(id, "")
	gone.Detached = true
	return gone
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

func newWorld(
	folders []domainfolder.Folder,
	placements map[domain.ThreadID]domainfolder.Placement,
	records ...agent.Thread,
) world {
	return world{
		folders: fakeFolders{snapshot: folder.Snapshot{
			Tree:   domainfolder.Load(spaceID, folders, placements),
			Rev:    folderRev,
			Offset: folderSeq,
		}},
		threads: fakeThreads{records: records, offset: threadSeq},
		extensions: fakeExtensions{
			catalogue: registry.Catalogue{Interfaces: []registry.Provision{{Provider: gitOwner, Available: true}}},
			rules:     map[string][]extension.ConstraintRule{},
		},
	}
}

func record(
	id string,
) agent.Thread {
	return agent.Thread{ID: id, SpaceID: spaceID}
}

func folderIDs(
	snapshot structure.ReadSnapshot,
) (
	ids []string,
) {
	for _, shown := range snapshot.Folders {
		ids = append(ids, shown.ID)
	}
	return ids
}

func threadIDs(
	snapshot structure.ReadSnapshot,
) (
	ids []string,
) {
	for _, shown := range snapshot.Threads {
		ids = append(ids, shown.ID)
	}
	return ids
}
