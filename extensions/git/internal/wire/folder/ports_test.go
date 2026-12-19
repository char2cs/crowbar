package folder_test

import (
	"reflect"
	"testing"

	"go.bytecodealliance.org/cm"

	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	witsettings "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/settings"
	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	domainfile "github.com/char2cs/crowbar/extensions/git/internal/cli/file"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakestorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	folderstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	domainsurface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	domainspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	domainentry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	"github.com/char2cs/crowbar/extensions/git/internal/host/setting"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	decorewire "github.com/char2cs/crowbar/extensions/git/internal/wire/decorate"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/exclusion"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/refresh"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/store"
	ignorewire "github.com/char2cs/crowbar/extensions/git/internal/wire/ignore"
	lockwire "github.com/char2cs/crowbar/extensions/git/internal/wire/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

var (
	_ store.Index      = (*hostfolder.Port)(nil)
	_ store.Upserter   = (*hostfolder.Port)(nil)
	_ store.Remover    = (*hostfolder.Port)(nil)
	_ exclusion.Pusher = (*hostfolder.Port)(nil)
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
	listed    []domainspec.Folder
	upserted  []domainspec.Spec
	revisions []*uint64
	removed   []removal
	pushed    []patternPush
	failure   error
}

func (f *folders) List(space string) (
	listed []domainspec.Folder,
	err error,
) {
	return f.listed, f.failure
}

func (f *folders) Upsert(
	spec domainspec.Spec,
	expectedRev *uint64,
) (
	folder domainspec.Folder,
	err error,
) {
	f.upserted = append(f.upserted, spec)
	f.revisions = append(f.revisions, expectedRev)
	var held uint64
	if expectedRev != nil {
		held = *expectedRev
	}
	return domainspec.Folder{Spec: spec, ID: "id-1", Rev: held + 1}, f.failure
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

func denied(kind problem.ErrorKind) error {
	return problem.Error{Kind: kind, Message: "no"}
}

func pointerTo[T any](value T) *T {
	return &value
}

type refreshed struct {
	stored []folderstore.Stored
}

func (r *refreshed) Refresh(
	space string,
	stored folderstore.Stored,
) error {
	r.stored = append(r.stored, stored)
	return nil
}

func TestDepsDriveTheFolderServiceOverHostPorts(t *testing.T) {
	repo := hostFolder("f1", repoKey, repoRoot, "crowbar")
	tree := hostFolder("f2", treeKey, treePath, "old")
	tree.Spec.Parent = pointerTo(repoKey)
	tree.Spec.State = domainspec.State{Phase: domainspec.PhaseReady}
	source := &folders{listed: []domainspec.Folder{repo, tree}}
	after := &refreshed{}
	var files domainentry.Files = disk{content: []byte("*.log\n"), entries: []domainentry.Entry{{Name: ".gitignore"}}}
	deps := wire.NewDeps(wire.Ports{
		Index:     source,
		Upserter:  source,
		Remover:   source,
		Pusher:    source,
		Files:     files,
		Runner:    &runner{result: cli.Result{}},
		Lister:    lister{entries: []worktree.Entry{{Path: repoRoot, Branch: "main"}, {Path: treePath, Branch: "feat"}}},
		Locks:     checker{failure: veto.RefusedError{Operation: scope.Rename}},
		Refresher: after,
	})
	if err := folder.New(deps).Reconcile(spaceID); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	restyled := source.upserted[len(source.upserted)-1]
	locked := restyled.Style.Font == style.FontMono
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

type (
	decorated    = cm.Result[witdecorations.Error, struct{}, witdecorations.Error]
	constrained  = cm.Result[witconstraints.Error, struct{}, witconstraints.Error]
	getResult    = cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]
	setResult    = cm.Result[witstorage.ErrorShape, uint64, witstorage.Error]
	deleteResult = cm.Result[witstorage.Error, struct{}, witstorage.Error]
	listResult   = cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error]
)

type hostSurface struct {
	shown map[string]cm.List[witdecorations.Decoration]
	rules map[string][]string
}

func targetName(target witdecorations.Target) string {
	switch {
	case target.Folder() != nil:
		return "folder:" + *target.Folder()
	case target.Thread() != nil:
		return "thread:" + *target.Thread()
	}
	file := target.File()
	return "file:" + file[0] + file[1]
}

func (h *hostSurface) decorationImports() domainsurface.Imports {
	return domainsurface.Imports{
		Get: func(
			target witdecorations.Target,
			surface string,
		) cm.List[witdecorations.Decoration] {
			return h.shown[targetName(target)+" "+surface]
		},
		Set: func(
			target witdecorations.Target,
			surface string,
			items cm.List[witdecorations.Decoration],
		) decorated {
			h.shown[targetName(target)+" "+surface] = items
			return cm.OK[decorated](struct{}{})
		},
		Clear: func(
			target witdecorations.Target,
			surface string,
		) decorated {
			delete(h.shown, targetName(target)+" "+surface)
			return cm.OK[decorated](struct{}{})
		},
	}
}

func (h *hostSurface) constraintImports() constraint.Imports {
	return constraint.Imports{
		Set: func(
			target witconstraints.Target,
			rules cm.List[witconstraints.Constraint],
		) constrained {
			names := make([]string, 0, rules.Len())
			for _, rule := range rules.Slice() {
				names = append(names, rule.On.String()+" "+rule.Effect.String())
			}
			h.rules[*target.Folder()] = names
			return cm.OK[constrained](struct{}{})
		},
		Clear: func(target witconstraints.Target) constrained {
			delete(h.rules, *target.Folder())
			return cm.OK[constrained](struct{}{})
		},
	}
}

func storeOver(store *fakestorage.Storage) kv.Imports {
	return kv.Imports{
		Get: func(key string) getResult {
			entry, found, _ := store.Get(key)
			if !found {
				return cm.OK[getResult](cm.None[witstorage.Entry]())
			}
			return cm.OK[getResult](cm.Some(witstorage.Entry{Value: cm.ToList(entry.Value), Revision: entry.Revision}))
		},
		Set: func(
			key string,
			value cm.List[uint8],
			ifRevision cm.Option[uint64],
		) setResult {
			revision, err := store.Set(key, value.Slice(), ifRevision.Some())
			if err != nil {
				return cm.Err[setResult](types.ErrorConflict(revision))
			}
			return cm.OK[setResult](revision)
		},
		Delete: func(
			key string,
			ifRevision cm.Option[uint64],
		) deleteResult {
			return cm.OK[deleteResult](struct{}{})
		},
		List: func(prefix string) listResult {
			keys, _ := store.List(prefix)
			return cm.OK[listResult](cm.ToList(keys))
		},
	}
}

func noSettings() setting.Imports {
	return setting.Imports{
		Get: func(key string) cm.Option[witsettings.JSON] {
			return cm.None[witsettings.JSON]()
		},
	}
}

func TestSpaceOpenedSequenceLeavesTheDecorationsConstraintsAndIgnorePatterns(t *testing.T) {
	placeholderKey := owner.BranchKey(repoRoot, "dev")
	placeholder := hostFolder("f3", placeholderKey, "", "dev")
	placeholder.Spec.Parent = pointerTo(repoKey)
	tree := hostFolder("f2", treeKey, treePath, "feat")
	tree.Spec.Parent = pointerTo(repoKey)
	source := &folders{listed: []domainspec.Folder{hostFolder("f1", repoKey, repoRoot, "crowbar"), tree, placeholder}}
	surface := &hostSurface{shown: map[string]cm.List[witdecorations.Decoration]{}, rules: map[string][]string{}}
	store := fakestorage.NewStorage(fault.NewFaults())
	var files domainentry.Files = disk{content: []byte("*.log\n"), entries: []domainentry.Entry{{Name: ".gitignore"}}}
	locks := lockwire.NewDeps(lockwire.Ports{
		Store:       storage.NewLockStore(storeOver(store)),
		Badges:      decoration.NewBadges(surface.decorationImports()),
		Actions:     decoration.NewActions(surface.decorationImports()),
		Constraints: constraint.New(surface.constraintImports()),
	})
	service := lock.New(locks)
	run := &recorder{
		snapshot: status.Snapshot{Branch: "feat", Added: 2, Entries: []status.Entry{{Path: "a.go", Kind: status.KindModified}}},
		threads:  map[string][]state.Thread{treeKey: {{ID: "t1"}}},
		pull:     &pull.PRInfo{Status: "open"},
	}
	refresher := wire.NewRefresher(refresh.Refreshing{
		Index:    source,
		Lister:   lister{entries: []worktree.Entry{{Path: repoRoot, Branch: "main"}, {Path: treePath, Branch: "feat"}}},
		Statuses: run,
		Decorations: decorate.New(decorewire.NewDeps(decorewire.Ports{
			Decorations: decoration.NewDecorate(surface.decorationImports()),
			Settings:    setting.New(noSettings()),
			Marked:      storage.NewMarked(storeOver(store)),
		})),
		Ignores: ignore.New(ignorewire.NewDeps(ignorewire.Ports{
			Index:       source,
			Pusher:      source,
			Files:       files,
			Git:         &runner{},
			Decorations: surface.decorationImports(),
		})),
		Locks:   service,
		Threads: run,
		Pulls:   run,
	})
	deps := wire.NewDeps(wire.Ports{
		Index:     source,
		Upserter:  source,
		Remover:   source,
		Pusher:    source,
		Files:     files,
		Runner:    &runner{},
		Lister:    lister{entries: []worktree.Entry{{Path: repoRoot, Branch: "main"}, {Path: treePath, Branch: "feat"}}},
		Locks:     service,
		Refresher: refresher,
	})
	if err := folder.New(deps).Refresh(spaceID, repoKey); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	for _, name := range []string{"folder:f2 row.subtitle", "file:space/w/a.go row.badges", "thread:t1 thread-header.chips", "folder:f2 row.actions"} {
		if _, found := surface.shown[name]; !found {
			t.Errorf("%s not decorated; shown = %v", name, surface.shown)
		}
	}
	if _, found := surface.shown["folder:f3 row.subtitle"]; found {
		t.Errorf("placeholder decorated")
	}
	if want := []string{"move run"}; !reflect.DeepEqual(surface.rules["f2"], want) || surface.rules["f1"] != nil {
		t.Errorf("rules = %v, want f2 %v and none for the repo", surface.rules, want)
	}
	pushed := map[string][]string{}
	for _, push := range source.pushed {
		pushed[push.key] = push.patterns
	}
	_, placeholderPushed := pushed[placeholderKey]
	repoPatterns := pushed[repoKey]
	keptGit := repoPatterns[len(repoPatterns)-1] == "!/.git/**"
	onlyOwned := !placeholderPushed && len(pushed) == 2
	if !onlyOwned || !keptGit {
		t.Errorf("pushed = %v", pushed)
	}
	for _, key := range []string{"badged/f2"} {
		if entry, found, _ := store.Get(key); !found || string(entry.Value) != `["/w/a.go"]` {
			t.Errorf("%s = %q found = %v", key, entry.Value, found)
		}
	}
}

type disk struct {
	content []byte
	entries []domainentry.Entry
	failure error
}

func (d disk) Read(
	path string,
	offset uint64,
	length uint32,
) (
	data []byte,
	err error,
) {
	return d.content, d.failure
}

func (d disk) ReadFile(path string) (
	content []byte,
	err error,
) {
	return d.content, d.failure
}

func (d disk) ReadDir(path string) (
	entries []domainentry.Entry,
	err error,
) {
	return d.entries, d.failure
}

func (d disk) Stat(path string) (
	entry domainfile.Entry,
	err error,
) {
	return domainfile.Entry{}, d.failure
}

func (d disk) Remove(path string) error {
	return d.failure
}

type runner struct {
	result  cli.Result
	failure error
	dirs    []string
	args    [][]string
}

func (r *runner) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	r.dirs = append(r.dirs, dir)
	r.args = append(r.args, args)
	return r.result, r.failure
}

type lister struct {
	entries []worktree.Entry
	failure error
}

func (l lister) List(repo string) (
	entries []worktree.Entry,
	err error,
) {
	return l.entries, l.failure
}
