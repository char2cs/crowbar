package folder_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

var (
	_ wire.Index    = (*hostfolder.Port)(nil)
	_ wire.Upserter = (*hostfolder.Port)(nil)
	_ wire.Remover  = (*hostfolder.Port)(nil)
	_ wire.Pusher   = (*hostfolder.Port)(nil)
)

type removal struct {
	space string
	key   string
}

type patternPush struct {
	space    string
	key      string
	patterns []string
}

type folders struct {
	listed    []hostfolder.Folder
	upserted  []hostfolder.Spec
	revisions []*uint64
	removed   []removal
	pushed    []patternPush
	failure   error
}

func (f *folders) List(space string) (
	listed []hostfolder.Folder,
	err error,
) {
	return f.listed, f.failure
}

func (f *folders) Upsert(
	spec hostfolder.Spec,
	expectedRev *uint64,
) (
	folder hostfolder.Folder,
	err error,
) {
	f.upserted = append(f.upserted, spec)
	f.revisions = append(f.revisions, expectedRev)
	return hostfolder.Folder{Spec: spec, ID: "id-1", Rev: *expectedRev + 1}, f.failure
}

func (f *folders) Remove(
	space string,
	key string,
) error {
	f.removed = append(f.removed, removal{space: space, key: key})
	return f.failure
}

func (f *folders) SetIgnorePatterns(
	space string,
	key string,
	patterns []string,
) error {
	f.pushed = append(f.pushed, patternPush{space: space, key: key, patterns: patterns})
	return f.failure
}

func denied(kind guest.ErrorKind) error {
	return guest.Error{Kind: kind, Message: "no"}
}

func pointerTo[T any](value T) *T {
	return &value
}

type refreshed struct {
	stored []folder.Stored
}

func (r *refreshed) Refresh(
	space string,
	stored folder.Stored,
) error {
	r.stored = append(r.stored, stored)
	return nil
}

func TestDepsDriveTheFolderServiceOverHostPorts(t *testing.T) {
	repo := hostFolder("f1", repoKey, repoRoot, "crowbar")
	tree := hostFolder("f2", treeKey, treePath, "old")
	tree.Spec.Parent = pointerTo(repoKey)
	tree.Spec.State = hostfolder.State{Phase: hostfolder.PhaseReady}
	source := &folders{listed: []hostfolder.Folder{repo, tree}}
	after := &refreshed{}
	var files hostfs.Files = disk{content: []byte("*.log\n"), entries: []hostfs.Entry{{Name: ".gitignore"}}}
	deps := wire.NewDeps(wire.Ports{
		Index:     source,
		Upserter:  source,
		Remover:   source,
		Pusher:    source,
		Files:     files,
		Runner:    &runner{result: cli.Result{}},
		Lister:    lister{entries: []worktree.Entry{{Path: repoRoot, Branch: "main"}, {Path: treePath, Branch: "feat"}}},
		Locks:     checker{failure: lock.RefusedError{Operation: lock.Rename}},
		Refresher: after,
	})
	if err := folder.New(deps).Reconcile(spaceID); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	restyled := source.upserted[len(source.upserted)-1]
	locked := restyled.Style.Font == hostfolder.FontMono
	renamed := restyled.Key == treeKey && restyled.Style.Label == "feat"
	if !renamed || !locked {
		t.Fatalf("restyled = %+v", restyled)
	}
	pushedKeys := []string{source.pushed[0].key, source.pushed[1].key}
	if !reflect.DeepEqual(pushedKeys, []string{repoKey, treeKey}) {
		t.Fatalf("pushed keys = %v", pushedKeys)
	}
	if source.pushed[0].patterns[len(source.pushed[0].patterns)-1] != "!/.git/**" {
		t.Fatalf("patterns = %v", source.pushed[0].patterns)
	}
}
