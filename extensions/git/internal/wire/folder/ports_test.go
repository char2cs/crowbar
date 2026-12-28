package folder_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/lockstore"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/markstore"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/rowstore"

	surface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	kv "github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	porcelain "github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"go.bytecodealliance.org/cm"

	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	witsettings "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/settings"
	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/drift"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	folderrepo "github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	folderstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	decorationlock "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/lock"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/setting"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	decorewire "github.com/char2cs/crowbar/extensions/git/internal/wire/decorate"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/store"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/refresh"
	ignorewire "github.com/char2cs/crowbar/extensions/git/internal/wire/ignore"
	lockwire "github.com/char2cs/crowbar/extensions/git/internal/wire/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/refusal"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	fakestorage "github.com/char2cs/crowbar/extensions/git/tests/fake/storage"
)

var (
	_ store.Index       = hostfolder.Reader(nil)
	_ store.Upserter    = hostfolder.Writer(nil)
	_ store.Remover     = hostfolder.Writer(nil)
	_ ignorewire.Pusher = hostfolder.Reviser(nil)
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
	listed    []spec.Folder
	upserted  []spec.Spec
	revisions []*uint64
	removed   []removal
	pushed    []patternPush
	failure   error
	lists     int
}

func (f *folders) List(space string) (
	listed []spec.Folder,
	err error,
) {
	f.lists++
	return f.listed, f.failure
}

func (f *folders) Upsert(
	item spec.Spec,
	expectedRev *uint64,
) (
	stored spec.Folder,
	err error,
) {
	f.upserted = append(f.upserted, item)
	f.revisions = append(f.revisions, expectedRev)
	var held uint64
	if expectedRev != nil {
		held = *expectedRev
	}
	return spec.Folder{Spec: item, ID: "id-1", Rev: held + 1}, f.failure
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

func pointerTo[T any](value T) *T {
	return &value
}

type refreshed struct {
	stored  []folderstore.Entry
	offered []string
}

func (r *refreshed) Offer(
	_ string,
	stored folderstore.Entry,
) {
	r.offered = append(r.offered, stored.Spec.Key)
}

func (r *refreshed) OfferListed(
	_ string,
	stored folderstore.Entry,
	_ []folderrepo.Worktree,
) {
	r.offered = append(r.offered, stored.Spec.Key)
}

func (r *refreshed) Refresh(
	space string,
	stored folderstore.Entry,
) error {
	r.stored = append(r.stored, stored)
	return nil
}

type handed struct {
	waiting []string
}

func (h *handed) Spread(
	_ string,
	_ string,
	keys []string,
) error {
	for _, key := range keys {
		if !slices.Contains(h.waiting, key) {
			h.waiting = append(h.waiting, key)
		}
	}
	return nil
}

func (h *handed) deliver(
	service folder.Service,
	event string,
) (err error) {
	err = service.Events()[event](invocation.Call{SpaceID: spaceID}, invocation.Event{Name: event})
	for len(h.waiting) > 0 {
		next := h.waiting[0]
		h.waiting = h.waiting[1:]
		err = errors.Join(err, service.Events()["fs.changed"](invocation.Call{SpaceID: spaceID, FolderKey: next}, invocation.Event{}))
	}
	return err
}

func seenIn(backing *fakestorage.Storage) drift.Seen {
	return rowstore.NewMarks(fakestorage.Table(backing))
}

func TestDepsDriveTheFolderServiceOverHostPorts(t *testing.T) {
	repo := hostFolder("f1", repoKey, repoRoot, "crowbar")
	tree := hostFolder("f2", treeKey, treePath, "old")
	tree.Spec.Parent = pointerTo(repoKey)
	tree.Spec.State = spec.State{Phase: spec.PhaseReady}
	source := &folders{listed: []spec.Folder{repo, tree}}
	after, hand := &refreshed{}, &handed{}
	var files entry.Files = disk{content: []byte("*.log\n")}
	deps := wire.NewDeps(wire.Ports{
		Index:     source,
		Upserter:  source,
		Remover:   source,
		Files:     files,
		Runner:    &runner{result: cli.Result{}},
		Lister:    lister{entries: []checkout.Entry{{Path: repoRoot, Branch: "main"}, {Path: treePath, Branch: "feat"}}},
		Locks:     checker{failure: veto.RefusedError{Operation: scope.Rename}},
		Refresher: after,
		Rows:      after,
		Seen:      seenIn(fakestorage.NewStorage(fault.NewFaults())),
		Errands:   hand,
	})
	if err := hand.deliver(folder.New(deps), "space.opened"); err != nil {
		t.Fatalf("open: %v", err)
	}
	if !reflect.DeepEqual(after.offered, []string{repoKey, treeKey}) {
		t.Fatalf("offered = %v", after.offered)
	}
	restyled := source.upserted[len(source.upserted)-1]
	locked := restyled.Style.Font == style.FontMono
	renamed := restyled.Key == treeKey && restyled.Style.Label == "feat"
	if !renamed || !locked {
		t.Fatalf("restyled = %+v", restyled)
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

func (h *hostSurface) decorationImports() surface.Imports {
	return surface.Imports{
		Release: handover.Free,
		Get: func(
			target witdecorations.Target,
			surfaceName string,
		) cm.List[witdecorations.Decoration] {
			return h.shown[targetName(target)+" "+surfaceName]
		},
		Set: func(
			target witdecorations.Target,
			surfaceName string,
			items cm.List[witdecorations.Decoration],
		) decorated {
			h.shown[targetName(target)+" "+surfaceName] = items
			return cm.OK[decorated](struct{}{})
		},
		Clear: func(
			target witdecorations.Target,
			surfaceName string,
		) decorated {
			delete(h.shown, targetName(target)+" "+surfaceName)
			return cm.OK[decorated](struct{}{})
		},
	}
}

func (h *hostSurface) constraintImports() constraint.Imports {
	return constraint.Imports{
		Release: handover.Free,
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

func storeOver(backing *fakestorage.Storage) kv.Imports {
	return kv.Imports{
		Release: handover.Free,
		Get: func(key string) getResult {
			item, found, _ := backing.Get(key)
			if !found {
				return cm.OK[getResult](cm.None[witstorage.Entry]())
			}
			return cm.OK[getResult](cm.Some(witstorage.Entry{Value: cm.ToList(item.Value), Revision: item.Revision}))
		},
		Set: func(
			key string,
			value cm.List[uint8],
			ifRevision cm.Option[uint64],
		) setResult {
			revision, err := backing.Set(key, value.Slice(), ifRevision.Some())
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
			keys, _ := backing.List(prefix)
			return cm.OK[listResult](cm.ToList(keys))
		},
	}
}

func noSettings() setting.Imports {
	return setting.Imports{
		Release: handover.Free,
		Get: func(key string) cm.Option[witsettings.JSON] {
			return cm.None[witsettings.JSON]()
		},
	}
}

func refreshing(
	source *folders,
	screen *hostSurface,
	backing *fakestorage.Storage,
	files entry.Files,
	discovery *runner,
	hand *handed,
) folder.Service {
	locks := lockwire.NewDeps(lockwire.Ports{
		Store:       lockstore.New(storeOver(backing)),
		Badges:      decorationlock.NewBadges(screen.decorationImports()),
		Constraints: constraint.New(screen.constraintImports()),
	})
	locking := lock.New(locks, wire.NewListing(source), unoffered{})
	run := &recorder{
		snapshot: porcelain.Snapshot{Branch: "feat", Added: 2},
		entries:  []porcelain.Entry{{Path: "a.go", Kind: porcelain.KindModified}},
		threads:  map[string][]state.Thread{treeKey: {{ID: "t1"}}},
		pull:     pr.Record{Branch: "feat", Status: pr.PullOpen},
	}
	refresher := wire.NewRefresher(refresh.Refresh{
		Index:    source,
		Lister:   lister{entries: []checkout.Entry{{Path: repoRoot, Branch: "main"}, {Path: treePath, Branch: "feat"}}},
		Statuses: run,
		Decorations: decorate.New(decorewire.NewDeps(decorewire.Ports{
			Decorations: decoration.NewDecorate(screen.decorationImports()),
			Settings:    setting.New(noSettings()),
			Marked:      markstore.New(storeOver(backing)),
		})),
		Ignores: ignore.New(ignorewire.NewDeps(ignorewire.Ports{
			Index:       source,
			Pusher:      source,
			Files:       files,
			Git:         discovery,
			Decorations: screen.decorationImports(),
		})),
		Locks:   locking,
		Guard:   refusal.NewLocks(locking),
		Threads: run,
		Pulls:   run,
	}, run)
	deps := wire.NewDeps(wire.Ports{
		Index:     source,
		Upserter:  source,
		Remover:   source,
		Files:     files,
		Runner:    &runner{},
		Lister:    lister{entries: []checkout.Entry{{Path: repoRoot, Branch: "main"}, {Path: treePath, Branch: "feat"}}},
		Locks:     locking,
		Refresher: refresher,
		Rows:      &refreshed{},
		Seen:      seenIn(backing),
		Errands:   hand,
	})
	return folder.New(deps)
}

func TestIgnorePatternsPushedOnEveryRefresh(t *testing.T) {
	source := &folders{listed: []spec.Folder{hostFolder("f1", repoKey, repoRoot, "crowbar")}}
	screen := &hostSurface{shown: map[string]cm.List[witdecorations.Decoration]{}, rules: map[string][]string{}}
	var files entry.Files = disk{content: []byte("*.log\n")}
	service := refreshing(source, screen, fakestorage.NewStorage(fault.NewFaults()), files, listedIgnores(), &handed{})
	for attempt := range 2 {
		source.pushed = nil
		if err := service.Refresh(spaceID, repoKey); err != nil {
			t.Fatalf("refresh %d: %v", attempt, err)
		}
		if len(source.pushed) != 1 || source.pushed[0].key != repoKey {
			t.Fatalf("refresh %d pushed %v, want the repo's patterns again", attempt, source.pushed)
		}
	}
}

func TestSpaceOpenedSequenceLeavesTheDecorationsConstraintsAndIgnorePatterns(t *testing.T) {
	placeholderKey := owner.BranchKey(repoRoot, "dev")
	placeholder := hostFolder("f3", placeholderKey, "", "dev")
	placeholder.Spec.Parent = pointerTo(repoKey)
	tree := hostFolder("f2", treeKey, treePath, "feat")
	tree.Spec.Parent = pointerTo(repoKey)
	source := &folders{listed: []spec.Folder{hostFolder("f1", repoKey, repoRoot, "crowbar"), tree, placeholder}}
	screen := &hostSurface{shown: map[string]cm.List[witdecorations.Decoration]{}, rules: map[string][]string{}}
	backing := fakestorage.NewStorage(fault.NewFaults())
	discovery := listedIgnores()
	var files entry.Files = disk{content: []byte("*.log\n")}
	hand := &handed{}
	if err := hand.deliver(refreshing(source, screen, backing, files, discovery, hand), "space.opened"); err != nil {
		t.Fatalf("open: %v", err)
	}
	for _, name := range []string{"folder:f2 row.subtitle", "file:space/w/a.go row.badges", "thread:t1 thread-header.chips"} {
		if _, found := screen.shown[name]; !found {
			t.Errorf("%s not decorated; shown = %v", name, screen.shown)
		}
	}
	if _, found := screen.shown["folder:f3 row.subtitle"]; found {
		t.Errorf("placeholder decorated")
	}
	if want := []string{"move run"}; !reflect.DeepEqual(screen.rules["f2"], want) || screen.rules["f1"] != nil {
		t.Errorf("rules = %v, want f2 %v and none for the repo", screen.rules, want)
	}
	pushed := map[string][]string{}
	for _, push := range source.pushed {
		pushed[push.key] = push.patterns
	}
	_, placeholderPushed := pushed[placeholderKey]
	repoPatterns := pushed[repoKey]
	keptGit := repoPatterns[len(repoPatterns)-1] == "!/.git/**"
	onlyOwned := !placeholderPushed && len(pushed) == 2
	if want := []string{repoRoot, treePath}; !reflect.DeepEqual(discovery.dirs, want) || len(source.pushed) != len(want) {
		t.Errorf("discovered in %v with %d pushes, want each checkout listed and pushed once", discovery.dirs, len(source.pushed))
	}
	if !onlyOwned || !keptGit {
		t.Errorf("pushed = %v", pushed)
	}
	for _, key := range []string{"badged/f2"} {
		if item, found, _ := backing.Get(key); !found || string(item.Value) != `["/w/a.go"]` {
			t.Errorf("%s = %q found = %v", key, item.Value, found)
		}
	}
}

type disk struct {
	content []byte
	failure error
}

func listedIgnores() *runner {
	return &runner{result: cli.Result{Stdout: ".gitignore\x00"}}
}

func requirePatternsPushed(
	t *testing.T,
	event string,
) {
	t.Helper()
	hand := &handed{}
	tree := hostFolder("f2", treeKey, treePath, "feat")
	tree.Spec.Parent = pointerTo(repoKey)
	source := &folders{listed: []spec.Folder{hostFolder("f1", repoKey, repoRoot, "crowbar"), tree}}
	screen := &hostSurface{shown: map[string]cm.List[witdecorations.Decoration]{}, rules: map[string][]string{}}
	var files entry.Files = disk{content: []byte("*.log\n")}
	service := refreshing(source, screen, fakestorage.NewStorage(fault.NewFaults()), files, listedIgnores(), hand)
	if err := hand.deliver(service, event); err != nil {
		t.Fatalf("%s: %v", event, err)
	}
	var pushed []string
	for _, push := range source.pushed {
		pushed = append(pushed, push.key)
	}
	if want := []string{repoKey, treeKey}; !reflect.DeepEqual(pushed, want) {
		t.Fatalf("pushed = %v, want %v", pushed, want)
	}
}

func TestIgnorePatternsPushedOnEveryOpening(t *testing.T) {
	for _, event := range []string{"space.opened", "extension.activated", "permission.granted"} {
		t.Run(event, func(t *testing.T) {
			requirePatternsPushed(t, event)
		})
	}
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
	entries []entry.Entry,
	err error,
) {
	return nil, d.failure
}

func (d disk) Stat(path string) (
	item port.Entry,
	err error,
) {
	return port.Entry{}, d.failure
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
	entries []checkout.Entry
	failure error
	asked   *[]string
}

func (l lister) List(repo string) (
	entries []checkout.Entry,
	err error,
) {
	if l.asked != nil {
		*l.asked = append(*l.asked, repo)
	}
	return l.entries, l.failure
}

type checker struct {
	failure error
}

func (c checker) Check(
	key string,
	operation scope.Operation,
) error {
	return c.failure
}

type unoffered struct{}

func (unoffered) Offer(
	string,
	folderstore.Entry,
) {
}
