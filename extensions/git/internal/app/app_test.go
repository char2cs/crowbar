package app_test

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	witcalls "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/calls"
	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
	witfolders "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/folders"
	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
	binding "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/migration"
	witnet "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/net"
	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
	witsettings "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/settings"
	witspaces "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/spaces"
	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
	witthreads "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/threads"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	wallclock "github.com/char2cs/crowbar/extensions/git/internal/bindings/wasi/clocks/wall-clock"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	fakecall "github.com/char2cs/crowbar/extensions/git/internal/fake/call"
	fakeclock "github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	fakeconstraint "github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	fakedecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	fakeevent "github.com/char2cs/crowbar/extensions/git/internal/fake/event"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakefolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	fakefs "github.com/char2cs/crowbar/extensions/git/internal/fake/fs"
	fakelog "github.com/char2cs/crowbar/extensions/git/internal/fake/log"
	fakemigration "github.com/char2cs/crowbar/extensions/git/internal/fake/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/net"
	fakeoperation "github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	fakepair "github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	fakeprocess "github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	fakesetting "github.com/char2cs/crowbar/extensions/git/internal/fake/setting"
	fakestorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	fakethread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	call "github.com/char2cs/crowbar/extensions/git/internal/host/call"
	"github.com/char2cs/crowbar/extensions/git/internal/host/clock"
	constraint "github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	event "github.com/char2cs/crowbar/extensions/git/internal/host/event"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/host/log"
	"github.com/char2cs/crowbar/extensions/git/internal/host/migration"
	hostnet "github.com/char2cs/crowbar/extensions/git/internal/host/net"
	"github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/host/process"
	"github.com/char2cs/crowbar/extensions/git/internal/host/random"
	setting "github.com/char2cs/crowbar/extensions/git/internal/host/setting"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
	"go.bytecodealliance.org/cm"
)

type serveCase struct {
	name  string
	serve func(w *testWorld) error
	check func(t *testing.T, w *testWorld)
}

func (tc serveCase) run(t *testing.T) {
	w := newTestWorld(t)
	if err := tc.serve(w); err != nil {
		t.Fatalf("serve: %v", err)
	}
	tc.check(t, w)
}

func serveAddRepo(w *testWorld) error {
	_, err := w.router.Action("git.add-repo", guest.Call{SpaceID: testSpace}, `{"path":"`+w.repo.Dir()+`"}`)
	return err
}

func serveBranchOut(w *testWorld) error {
	turn := turn.TurnInfo{ID: "turn-1"}
	w.host.Threads.Seed(fakethread.ThreadInfo{ID: "t1", SpaceID: testSpace, State: "idle", LastTurn: &turn}, "")
	call := guest.Call{SpaceID: testSpace, FolderKey: w.repoKey(), ThreadID: "t1", CWD: w.repo.Dir()}
	_, err := w.router.Tool("branch_out", call, `{"name":"feat-x"}`)
	return err
}

func requireRepoFolder(
	t *testing.T,
	w *testWorld,
) {
	listed, err := w.host.Folders.List(testSpace)
	stored := slices.ContainsFunc(listed, func(folder fakefolder.Folder) bool {
		return folder.Spec.Key == w.repoKey()
	})
	if err != nil || !stored {
		t.Fatalf("folders = %v, %v", listed, err)
	}
}

func requireQueuedMove(
	t *testing.T,
	w *testWorld,
) {
	if moves := w.host.Threads.Moves(); len(moves) != 1 {
		t.Fatalf("moves = %v", moves)
	}
}

func TestBuildServesEventsActionsAndToolsOverTheHost(t *testing.T) {
	cases := []serveCase{
		{"git.add-repo stores the repository folder", serveAddRepo, requireRepoFolder},
		{"branch_out queues the move", serveBranchOut, requireQueuedMove},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type baseCase struct {
	name  string
	setup func(t *testing.T, w *testWorld) guest.Call
	want  []string
}

func changedPaths(
	t *testing.T,
	value string,
) (paths []string) {
	var files []struct {
		Path string `json:"path"`
	}
	if err := guest.DecodeJSON([]byte(value), &files); err != nil {
		t.Fatalf("payload %q: %v", value, err)
	}
	for _, file := range files {
		paths = append(paths, file.Path)
	}
	return paths
}

func (tc baseCase) run(t *testing.T) {
	w := newTestWorld(t)
	call := tc.setup(t, w)
	result, err := w.router.Action("git.diff", call, `{"view":"files"}`)
	if err != nil {
		t.Fatalf("diff: %v", err)
	}
	got := changedPaths(t, result.Value)
	if !slices.Equal(got, tc.want) {
		t.Fatalf("files = %v, want %v", got, tc.want)
	}
}

func repositoryWithAScratchFile(
	t *testing.T,
	w *testWorld,
) guest.Call {
	w.seedRepo(t)
	w.repo.Write("scratch.txt", "new\n")
	return guest.Call{SpaceID: testSpace, FolderKey: w.repoKey(), CWD: w.repo.Dir()}
}

func worktreeBesideAChangedParent(
	t *testing.T,
	w *testWorld,
) guest.Call {
	w.seedRepo(t)
	key, _ := w.seedWorktree(t, "feat")
	w.repo.Write("only-in-parent.txt", "parent\n")
	return guest.Call{SpaceID: testSpace, FolderKey: key, CWD: worktreePath(key)}
}

func TestDiffBaseIsTheForkPointOfTheOwnedParent(t *testing.T) {
	cases := []baseCase{
		{"a repository diffs its working tree against HEAD", repositoryWithAScratchFile, []string{"scratch.txt"}},
		{"a worktree diffs only what it changed since it left its parent", worktreeBesideAChangedParent, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type statusView struct {
	Branch string  `json:"branch"`
	Parent *string `json:"parent"`
}

type statusCase struct {
	name       string
	setup      func(t *testing.T, w *testWorld) string
	wantBranch string
	wantParent string
	wantKind   guest.ErrorKind
}

func parentOf(view statusView) string {
	if view.Parent == nil {
		return ""
	}
	return *view.Parent
}

func (tc statusCase) run(t *testing.T) {
	w := newTestWorld(t)
	key := tc.setup(t, w)
	result, err := w.router.Action("git.status", guest.Call{SpaceID: testSpace, FolderKey: key}, "")
	if tc.wantKind != "" {
		if guest.AsError(err).Kind != tc.wantKind {
			t.Fatalf("err = %v, want kind %s", err, tc.wantKind)
		}
		return
	}
	var view statusView
	if err != nil || guest.DecodeJSON([]byte(result.Value), &view) != nil {
		t.Fatalf("status = %q, %v", result.Value, err)
	}
	if view.Branch != tc.wantBranch || parentOf(view) != tc.wantParent {
		t.Fatalf("payload = %s, want branch %q parent %q", result.Value, tc.wantBranch, tc.wantParent)
	}
}

func repositoryFolder(
	t *testing.T,
	w *testWorld,
) string {
	w.seedRepo(t)
	return w.repoKey()
}

func worktreeFolder(
	t *testing.T,
	w *testWorld,
) string {
	w.seedRepo(t)
	key, _ := w.seedWorktree(t, "feat")
	return key
}

func unknownFolder(
	*testing.T,
	*testWorld,
) string {
	return "repo:/nowhere"
}

func TestStatusReadsTheFolderAndItsOwnedParentFromTheTree(t *testing.T) {
	cases := []statusCase{
		{name: "a repository has no parent", setup: repositoryFolder, wantBranch: "main"},
		{name: "a worktree reports the branch of its owned parent", setup: worktreeFolder, wantBranch: "feat", wantParent: "main"},
		{name: "a folder the tree does not know is refused", setup: unknownFolder, wantKind: guest.KindRefused},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestCoreRunsGitThroughTheProcessTable(t *testing.T) {
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	result, err := app.CoreGit(importsOver(host, repo), repo.Dir(), "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		t.Fatalf("git: %v", err)
	}
	if result.ExitCode != 0 || result.Stdout != "main\n" {
		t.Fatalf("result = %+v", result)
	}
}

type tcallCompleteResult = cm.Result[witcalls.Error, struct{}, witcalls.Error]

func tcallDecodeResult(value witcalls.ToolResult) (decoded turn.ToolResult) {
	decoded = turn.ToolResult{Text: value.Text, IsError: value.IsError}
	for _, image := range value.Images.Slice() {
		decoded.Images = append(decoded.Images, turn.ToolImage{Name: image.F0, Data: image.F1.Slice()})
	}
	return decoded
}

func tcallEncodeFault(err error) types.Error {
	var fault fakefault.Error
	if !errors.As(err, &fault) {
		return types.ErrorFailed(err.Error())
	}
	switch fault.Kind {
	case fakefault.KindNotFound:
		return types.ErrorNotFound(fault.Message)
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(fault.Message)
	}
	return types.ErrorFailed(fault.Message)
}

func tcallTableOf(source *fakecall.Calls) call.Imports {
	return call.Imports{
		Pending: func(
			timeoutMs uint64,
			onTimeout witcalls.ToolResult,
			topic string,
		) string {
			return source.Pending(timeoutMs, tcallDecodeResult(onTimeout), topic)
		},
		Complete: func(
			waitID string,
			value witcalls.ToolResult,
		) tcallCompleteResult {
			err := source.Complete(waitID, tcallDecodeResult(value))
			if err != nil {
				return cm.Err[tcallCompleteResult](tcallEncodeFault(err))
			}
			return cm.OK[tcallCompleteResult](struct{}{})
		},
		List: func(topic string) cm.List[string] {
			return cm.ToList(source.List(topic))
		},
	}
}

func tclockTableOver(source *fakeclock.Clock) clock.Imports {
	return clock.Imports{
		Now: func() wallclock.DateTime {
			now := source.Now()
			return wallclock.DateTime{Seconds: uint64(now.Unix()), Nanoseconds: uint32(now.Nanosecond())}
		},
		Sleep: source.Sleep,
	}
}

type tconstraintOutcome = cm.Result[witconstraints.Error, struct{}, witconstraints.Error]

func tconstraintEncodeFault(err error) types.Error {
	var fault fakefault.Error
	if !errors.As(err, &fault) {
		return types.ErrorFailed(err.Error())
	}
	switch fault.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(fault.Message))
	case fakefault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(fault.Message)
}

func tconstraintSettled(err error) tconstraintOutcome {
	if err == nil {
		return cm.OK[tconstraintOutcome](struct{}{})
	}
	return cm.Err[tconstraintOutcome](tconstraintEncodeFault(err))
}

func tconstraintTargetOf(target witconstraints.Target) view.Target {
	if folder := target.Folder(); folder != nil {
		return view.Target{Kind: view.TargetFolder, ID: *folder}
	}
	return view.Target{}
}

func tconstraintFakeRulesOf(rules []witconstraints.Constraint) (mapped []fakeconstraint.Constraint) {
	for _, rule := range rules {
		mapped = append(mapped, fakeconstraint.Constraint{On: rule.On.String(), Effect: rule.Effect.String(), Reason: rule.Reason, Then: rule.Then.Some()})
	}
	return mapped
}

func tconstraintTableOf(source *fakeconstraint.Constraints) constraint.Imports {
	return constraint.Imports{
		Set: func(
			target witconstraints.Target,
			rules cm.List[witconstraints.Constraint],
		) tconstraintOutcome {
			return tconstraintSettled(source.Set(tconstraintTargetOf(target), tconstraintFakeRulesOf(rules.Slice())))
		},
		Clear: func(target witconstraints.Target) tconstraintOutcome {
			return tconstraintSettled(source.Clear(tconstraintTargetOf(target)))
		},
	}
}

type tdecorationOutcome = cm.Result[witdecorations.Error, struct{}, witdecorations.Error]

func tdecorationEncodeFault(err error) types.Error {
	var fault fakefault.Error
	if errors.As(err, &fault) && fault.Kind == fakefault.KindFull {
		return types.ErrorFull()
	}
	return types.ErrorFailed(err.Error())
}

func tdecorationSettled(err error) tdecorationOutcome {
	if err == nil {
		return cm.OK[tdecorationOutcome](struct{}{})
	}
	return cm.Err[tdecorationOutcome](tdecorationEncodeFault(err))
}

func tdecorationTargetOf(target witdecorations.Target) view.Target {
	switch {
	case target.Folder() != nil:
		return view.Target{Kind: view.TargetFolder, ID: *target.Folder()}
	case target.Thread() != nil:
		return view.Target{Kind: view.TargetThread, ID: *target.Thread()}
	case target.Space() != nil:
		return view.Target{Kind: view.TargetSpace, ID: *target.Space()}
	}
	file := target.File()
	return view.Target{Kind: view.TargetFile, ID: file[0], Path: file[1]}
}

func tdecorationSegmentsOf(segments cm.List[types.Segment]) (mapped []view.Segment) {
	for _, segment := range segments.Slice() {
		mapped = append(mapped, view.Segment{Text: segment.Text, Tone: segment.Tone.String(), Mono: segment.Mono})
	}
	return mapped
}

func tdecorationPairsOf(params cm.List[[2]string]) (mapped []fakepair.Pair) {
	for _, param := range params.Slice() {
		mapped = append(mapped, fakepair.Pair{Key: param[0], Value: param[1]})
	}
	return mapped
}

func tdecorationFakeOf(item types.Decoration) fakedecoration.Decoration {
	switch {
	case item.Subtitle() != nil:
		return fakedecoration.Decoration{Subtitle: &view.Subtitle{Segments: tdecorationSegmentsOf(item.Subtitle().Segments), Priority: item.Subtitle().Priority}}
	case item.Badge() != nil:
		badge := item.Badge()
		return fakedecoration.Decoration{Badge: &fakedecoration.Badge{Icon: badge.Icon.Some(), Text: badge.Text.Some(), Tone: badge.Tone.String(), Tooltip: badge.Tooltip.Some(), Lead: badge.Lead, Compact: badge.Compact}}
	case item.Chip() != nil:
		chip := item.Chip()
		return fakedecoration.Decoration{Chip: &fakedecoration.Chip{Icon: chip.Icon.Some(), Segments: tdecorationSegmentsOf(chip.Segments), Tooltip: chip.Tooltip.Some(), Action: chip.Action.Some()}}
	case item.Notice() != nil:
		notice := item.Notice()
		return fakedecoration.Decoration{Notice: &view.Notice{Text: notice.Text, Tone: notice.Tone.String(), Action: notice.Action.Some(), TurnID: notice.TurnID.Some(), Params: tdecorationPairsOf(notice.Params)}}
	}
	var states []fakedecoration.ActionState
	for _, state := range item.Actions().Slice() {
		states = append(states, fakedecoration.ActionState{ID: state.ID, Enabled: state.Enabled, Checked: state.Checked.Some(), Label: state.Label.Some(), Tooltip: state.Tooltip.Some(), Params: tdecorationPairsOf(state.Params)})
	}
	return fakedecoration.Decoration{Actions: states}
}

func tdecorationToneNamed(name string) types.Tone {
	for tone := types.ToneNeutral; tone <= types.ToneAccent; tone++ {
		if tone.String() == name {
			return tone
		}
	}
	return types.ToneNeutral
}

func tdecorationOptionOf(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}

func tdecorationWireSegments(segments []view.Segment) cm.List[types.Segment] {
	var mapped []types.Segment
	for _, segment := range segments {
		mapped = append(mapped, types.Segment{Text: segment.Text, Tone: tdecorationToneNamed(segment.Tone), Mono: segment.Mono})
	}
	return cm.ToList(mapped)
}

func tdecorationWirePairs(pairs []fakepair.Pair) cm.List[[2]string] {
	var mapped [][2]string
	for _, pair := range pairs {
		mapped = append(mapped, [2]string{pair.Key, pair.Value})
	}
	return cm.ToList(mapped)
}

func tdecorationWireOf(item fakedecoration.Decoration) types.Decoration {
	switch {
	case item.Chip != nil:
		chip := item.Chip
		return types.DecorationChip(types.Chip{Icon: tdecorationOptionOf(chip.Icon), Segments: tdecorationWireSegments(chip.Segments), Tooltip: tdecorationOptionOf(chip.Tooltip), Action: tdecorationOptionOf(chip.Action)})
	case item.Notice != nil:
		notice := item.Notice
		return types.DecorationNotice(types.Notice{Text: notice.Text, Tone: tdecorationToneNamed(notice.Tone), Action: tdecorationOptionOf(notice.Action), TurnID: tdecorationOptionOf(notice.TurnID), Params: tdecorationWirePairs(notice.Params)})
	case item.Badge != nil:
		badge := item.Badge
		return types.DecorationBadge(types.Badge{Icon: tdecorationOptionOf(badge.Icon), Text: tdecorationOptionOf(badge.Text), Tone: tdecorationToneNamed(badge.Tone), Tooltip: tdecorationOptionOf(badge.Tooltip), Lead: badge.Lead, Compact: badge.Compact})
	}
	var states []types.ActionState
	for _, state := range item.Actions {
		states = append(states, types.ActionState{ID: state.ID, Enabled: state.Enabled, Checked: cm.None[bool](), Label: tdecorationOptionOf(state.Label), Tooltip: tdecorationOptionOf(state.Tooltip), Params: tdecorationWirePairs(state.Params)})
	}
	return types.DecorationActions(cm.ToList(states))
}

func tdecorationTableOf(source *fakedecoration.Decorations) decoration.Imports {
	return decoration.Imports{
		Get: func(
			target witdecorations.Target,
			surface string,
		) cm.List[witdecorations.Decoration] {
			var items []types.Decoration
			for _, item := range source.Get(tdecorationTargetOf(target), surface) {
				items = append(items, tdecorationWireOf(item))
			}
			return cm.ToList(items)
		},
		Set: func(
			target witdecorations.Target,
			surface string,
			items cm.List[witdecorations.Decoration],
		) tdecorationOutcome {
			var mapped []fakedecoration.Decoration
			for _, item := range items.Slice() {
				mapped = append(mapped, tdecorationFakeOf(item))
			}
			return tdecorationSettled(source.Set(tdecorationTargetOf(target), surface, mapped))
		},
		Clear: func(
			target witdecorations.Target,
			surface string,
		) tdecorationOutcome {
			return tdecorationSettled(source.Clear(tdecorationTargetOf(target), surface))
		},
	}
}

type teventEmitResult = cm.Result[witevents.Error, struct{}, witevents.Error]

func teventEncodeFault(err error) types.Error {
	var fault fakefault.Error
	if errors.As(err, &fault) && fault.Kind == fakefault.KindFull {
		return types.ErrorFull()
	}
	return types.ErrorFailed(err.Error())
}

func teventTableOf(source *fakeevent.Events) event.Imports {
	return event.Imports{
		Emit: func(
			name string,
			payload witevents.JSON,
		) teventEmitResult {
			err := source.Emit(name, string(payload))
			if err == nil {
				return cm.OK[teventEmitResult](struct{}{})
			}
			return cm.Err[teventEmitResult](teventEncodeFault(err))
		},
	}
}

type (
	tfolderFolderResult = cm.Result[witfolders.FolderShape, types.Folder, types.Error]
	tfolderListResult   = cm.Result[witfolders.ErrorShape, cm.List[types.Folder], types.Error]
	tfolderTextResult   = cm.Result[witfolders.ErrorShape, string, types.Error]
	tfolderUnitResult   = cm.Result[types.Error, struct{}, types.Error]
)

func tfolderTableOver(store *fakefolder.Folders) folder.Imports {
	return folder.Imports{
		Upsert: func(
			spec types.FolderSpec,
			expectedRev cm.Option[uint64],
		) tfolderFolderResult {
			stored, err := store.Upsert(tfolderToFakeSpec(spec), expectedRev.Some())
			if err != nil {
				return cm.Err[tfolderFolderResult](tfolderToBindingError(err))
			}
			return cm.OK[tfolderFolderResult](tfolderToBindingFolder(stored))
		},
		Remove: func(
			spaceID string,
			key types.FolderKey,
		) tfolderUnitResult {
			return tfolderToUnit(store.Remove(spaceID, string(key)))
		},
		List: func(spaceID string) tfolderListResult {
			listed, err := store.List(spaceID)
			if err != nil {
				return cm.Err[tfolderListResult](tfolderToBindingError(err))
			}
			bound := make([]types.Folder, 0, len(listed))
			for _, folder := range listed {
				bound = append(bound, tfolderToBindingFolder(folder))
			}
			return cm.OK[tfolderListResult](cm.ToList(bound))
		},
		AllocatePath: func(
			spaceID string,
			hint string,
		) tfolderTextResult {
			return tfolderToText(store.AllocatePath(spaceID, hint))
		},
		PutIcon: func(image cm.List[uint8]) tfolderTextResult {
			return tfolderToText(store.PutIcon(image.Slice()))
		},
		SetIgnorePatterns: func(
			spaceID string,
			key types.FolderKey,
			patterns cm.List[string],
		) tfolderUnitResult {
			return tfolderToUnit(store.SetIgnorePatterns(spaceID, string(key), patterns.Slice()))
		},
	}
}

func tfolderToUnit(err error) tfolderUnitResult {
	if err != nil {
		return cm.Err[tfolderUnitResult](tfolderToBindingError(err))
	}
	return cm.OK[tfolderUnitResult](struct{}{})
}

func tfolderToText(
	text string,
	err error,
) tfolderTextResult {
	if err != nil {
		return cm.Err[tfolderTextResult](tfolderToBindingError(err))
	}
	return cm.OK[tfolderTextResult](text)
}

func tfolderToBindingError(err error) types.Error {
	var failure fakefault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fakefault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fakefault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fakefault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fakefault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fakefault.KindTimeout:
		return types.ErrorTimeout()
	case fakefault.KindCancelled:
		return types.ErrorCancelled()
	case fakefault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func tfolderToFakeSpec(spec types.FolderSpec) fakefolder.FolderSpec {
	return fakefolder.FolderSpec{
		SpaceID:   spec.SpaceID,
		Key:       string(spec.Key),
		Parent:    tfolderToFakeKey(spec.Parent),
		Path:      spec.Path.Some(),
		Style:     tfolderToFakeStyle(spec.Style),
		State:     tfolderToFakeState(spec.State),
		ForThread: spec.ForThread.Some(),
	}
}

func tfolderToFakeKey(key cm.Option[types.FolderKey]) *string {
	held := key.Some()
	if held == nil {
		return nil
	}
	tfolderText := string(*held)
	return &tfolderText
}

func tfolderToFakeStyle(style types.Style) fakefolder.Style {
	return fakefolder.Style{
		Icon:      style.Icon,
		Font:      style.Font.String(),
		Label:     style.Label,
		Subtext:   style.Subtext.Some(),
		TitleFrom: style.TitleFrom.String(),
		View:      style.View.Some(),
	}
}

func tfolderToFakeState(state types.FolderState) fakefolder.FolderState {
	if detail := state.Busy(); detail != nil {
		return fakefolder.FolderState{Phase: fakefolder.PhaseBusy, Detail: *detail}
	}
	if detail := state.Failed(); detail != nil {
		return fakefolder.FolderState{Phase: fakefolder.PhaseFailed, Detail: *detail}
	}
	return fakefolder.FolderState{Phase: fakefolder.PhaseReady}
}

func tfolderToBindingFolder(folder fakefolder.Folder) types.Folder {
	return types.Folder{
		Spec:     tfolderToBindingSpec(folder.Spec),
		ID:       folder.ID,
		Rev:      folder.Rev,
		Detached: folder.Detached,
	}
}

func tfolderToBindingSpec(spec fakefolder.FolderSpec) types.FolderSpec {
	return types.FolderSpec{
		SpaceID:   spec.SpaceID,
		Key:       types.FolderKey(spec.Key),
		Parent:    tfolderToBindingKey(spec.Parent),
		Path:      tfolderToOption(spec.Path),
		Style:     tfolderToBindingStyle(spec.Style),
		State:     tfolderToBindingState(spec.State),
		ForThread: tfolderToOption(spec.ForThread),
	}
}

func tfolderToOption(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}

func tfolderToBindingKey(key *string) cm.Option[types.FolderKey] {
	if key == nil {
		return cm.None[types.FolderKey]()
	}
	return cm.Some(types.FolderKey(*key))
}

func tfolderToBindingStyle(style fakefolder.Style) types.Style {
	return types.Style{
		Icon:      style.Icon,
		Font:      tfolderToBindingFont(style.Font),
		Label:     style.Label,
		Subtext:   tfolderToOption(style.Subtext),
		TitleFrom: tfolderToBindingTitleFrom(style.TitleFrom),
		View:      tfolderToOption(style.View),
	}
}

func tfolderToBindingFont(font string) types.Font {
	switch font {
	case "heading":
		return types.FontHeading
	case "mono":
		return types.FontMono
	}
	return types.FontText
}

func tfolderToBindingTitleFrom(source string) types.TitleFrom {
	if source == "thread" {
		return types.TitleFromThread
	}
	return types.TitleFromLabel
}

func tfolderToBindingState(state fakefolder.FolderState) types.FolderState {
	switch state.Phase {
	case fakefolder.PhaseBusy:
		return types.FolderStateBusy(state.Detail)
	case fakefolder.PhaseFailed:
		return types.FolderStateFailed(state.Detail)
	}
	return types.FolderStateReady()
}

type (
	tfsReadResult   = cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error]
	tfsListResult   = cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error]
	tfsStatResult   = cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error]
	tfsRemoveResult = cm.Result[witfs.Error, struct{}, witfs.Error]
)

func tfsTableOver(source *fakefs.Fs) fs.Imports {
	return fs.Imports{
		Read:   tfsReadOver(source),
		List:   tfsListOver(source),
		Stat:   tfsStatOver(source),
		Remove: tfsRemoveOver(source),
	}
}

func tfsReadOver(source *fakefs.Fs) func(string, uint64, uint32) tfsReadResult {
	return func(
		path string,
		offset uint64,
		length uint32,
	) tfsReadResult {
		data, err := source.Read(path, offset, length)
		if err != nil {
			return cm.Err[tfsReadResult](tfsWitError(err))
		}
		return cm.OK[tfsReadResult](cm.ToList(data))
	}
}

func tfsListOver(source *fakefs.Fs) func(string) tfsListResult {
	return func(path string) tfsListResult {
		entries, err := source.List(path)
		if err != nil {
			return cm.Err[tfsListResult](tfsWitError(err))
		}
		listed := make([]witfs.Entry, 0, len(entries))
		for _, entry := range entries {
			listed = append(listed, tfsWitEntry(entry))
		}
		return cm.OK[tfsListResult](cm.ToList(listed))
	}
}

func tfsStatOver(source *fakefs.Fs) func(string) tfsStatResult {
	return func(path string) tfsStatResult {
		entry, err := source.Stat(path)
		if err != nil {
			return cm.Err[tfsStatResult](tfsWitError(err))
		}
		return cm.OK[tfsStatResult](tfsWitEntry(entry))
	}
}

func tfsRemoveOver(source *fakefs.Fs) func(string, witfs.Depth) tfsRemoveResult {
	return func(
		path string,
		depth witfs.Depth,
	) tfsRemoveResult {
		if err := source.Remove(path, fakefs.Depth(depth)); err != nil {
			return cm.Err[tfsRemoveResult](tfsWitError(err))
		}
		return cm.OK[tfsRemoveResult](struct{}{})
	}
}

func tfsWitEntry(entry fakefs.FsEntry) witfs.Entry {
	return witfs.Entry{Name: entry.Name, Dir: entry.Dir, Size: entry.Size, ModifiedMs: entry.ModifiedMs}
}

func tfsWitError(err error) types.Error {
	var failure fakefault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fakefault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fakefault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fakefault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fakefault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fakefault.KindTimeout:
		return types.ErrorTimeout()
	case fakefault.KindCancelled:
		return types.ErrorCancelled()
	case fakefault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func tlogLevelOf(level witlog.Level) fakelog.LogLevel {
	switch level {
	case witlog.LevelDebug:
		return fakelog.LevelDebug
	case witlog.LevelWarn:
		return fakelog.LevelWarn
	case witlog.LevelError:
		return fakelog.LevelError
	case witlog.LevelInfo:
		return fakelog.LevelInfo
	}
	return fakelog.LevelInfo
}

func tlogToneNameOf(tone witlog.Tone) string {
	switch tone {
	case types.TonePositive:
		return "positive"
	case types.ToneWarning:
		return "warning"
	case types.ToneNegative:
		return "negative"
	}
	return "neutral"
}

func tlogTableOf(sink *fakelog.Log) log.Imports {
	return log.Imports{
		Write: func(
			level witlog.Level,
			msg string,
		) {
			sink.Write(tlogLevelOf(level), msg)
		},
		Status: func(lines cm.List[cm.Tuple[witlog.Tone, string]]) {
			var mapped []fakelog.StatusLine
			for _, line := range lines.Slice() {
				mapped = append(mapped, fakelog.StatusLine{Tone: tlogToneNameOf(line.F0), Text: line.F1})
			}
			sink.Status(mapped)
		},
	}
}

type tmigrationResult = cm.Result[binding.ErrorShape, cm.List[cm.Tuple[string, cm.List[uint8]]], binding.Error]

func tmigrationEncodeError(failure fakefault.Error) types.Error {
	switch failure.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fakefault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fakefault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fakefault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fakefault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fakefault.KindTimeout:
		return types.ErrorTimeout()
	case fakefault.KindCancelled:
		return types.ErrorCancelled()
	case fakefault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func tmigrationTable(source *fakemigration.Migration) migration.Imports {
	return migration.Imports{Handoff: func() tmigrationResult {
		entries, err := source.Handoff()
		if err != nil {
			var failure fakefault.Error
			errors.As(err, &failure)
			return cm.Err[tmigrationResult](tmigrationEncodeError(failure))
		}
		records := make([]cm.Tuple[string, cm.List[uint8]], 0, len(entries))
		for _, entry := range entries {
			records = append(records, cm.Tuple[string, cm.List[uint8]]{F0: entry.Name, F1: cm.ToList(entry.Data)})
		}
		return cm.OK[tmigrationResult](cm.ToList(records))
	}}
}

func tnetEncodeFault(err error) types.Error {
	var fault fakefault.Error
	if errors.As(err, &fault) && fault.Kind == fakefault.KindUnavailable {
		return types.ErrorUnavailable(fault.Message)
	}
	return types.ErrorFailed(err.Error())
}

func tnetFakeRequestOf(req witnet.Request) (mapped net.NetRequest) {
	mapped = net.NetRequest{Method: req.Method, URL: req.URL, TimeoutMs: req.TimeoutMs.Some()}
	for _, header := range req.Headers.Slice() {
		mapped.Headers = append(mapped.Headers, fakepair.Pair{Key: header[0], Value: header[1]})
	}
	return mapped
}

func tnetWireResponseOf(response net.NetResponse) witnet.Response {
	var headers [][2]string
	for _, header := range response.Headers {
		headers = append(headers, [2]string{header.Key, header.Value})
	}
	return witnet.Response{Status: response.Status, Headers: cm.ToList(headers), Body: cm.ToList(response.Body)}
}

func tnetTableOf(source *net.Net) hostnet.Imports {
	return hostnet.Imports{
		Fetch: func(req witnet.Request) (
			response witnet.Response,
			failure *witnet.Error,
		) {
			fetched, err := source.Fetch(tnetFakeRequestOf(req))
			if err != nil {
				fault := tnetEncodeFault(err)
				return witnet.Response{}, &fault
			}
			return tnetWireResponseOf(fetched), nil
		},
	}
}

type (
	toperationStartResult = cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]
	toperationUnitResult  = cm.Result[types.Error, struct{}, types.Error]
)

type toperationHarness struct {
	host  *fake.Host
	drops map[witoperations.Operation]int
}

func (h *toperationHarness) imports() operation.Imports {
	return operation.Imports{
		Start: func(
			kind string,
			label string,
			folder cm.Option[types.FolderKey],
			thread cm.Option[string],
		) toperationStartResult {
			var folderKey *string
			if held := folder.Some(); held != nil {
				key := string(*held)
				folderKey = &key
			}
			_, err := h.host.Operations.Start(kind, label, folderKey, thread.Some())
			if err != nil {
				return cm.Err[toperationStartResult](toperationToBindingError(err))
			}
			return cm.OK[toperationStartResult](witoperations.Operation(len(h.host.Operations.Started())))
		},
		ID: func(handle witoperations.Operation) string {
			return h.operation(handle).ID()
		},
		SaveState: func(
			handle witoperations.Operation,
			state types.JSON,
		) {
			h.operation(handle).SaveState(string(state))
		},
		Progress: func(
			handle witoperations.Operation,
			percent cm.Option[uint8],
			text string,
		) {
			h.operation(handle).Progress(percent.Some(), text)
		},
		Cancelled: func(handle witoperations.Operation) bool {
			return h.operation(handle).Cancelled()
		},
		Finish: func(
			handle witoperations.Operation,
			outcome witoperations.Outcome,
		) toperationUnitResult {
			err := h.operation(handle).Finish(toperationToFakeOutcome(outcome))
			if err != nil {
				return cm.Err[toperationUnitResult](toperationToBindingError(err))
			}
			return cm.OK[toperationUnitResult](struct{}{})
		},
		Drop: func(handle witoperations.Operation) {
			h.drops[handle]++
		},
	}
}

func (h *toperationHarness) operation(handle witoperations.Operation) *fakeoperation.Operation {
	return h.host.Operations.Started()[int(handle)-1]
}

func toperationToFakeOutcome(outcome witoperations.Outcome) fakeoperation.Outcome {
	if failed := outcome.Failed(); failed != nil {
		return fakeoperation.Outcome{Succeeded: false, Text: *failed}
	}
	note := outcome.Succeeded().Some()
	if note == nil {
		return fakeoperation.Outcome{Succeeded: true}
	}
	return fakeoperation.Outcome{Succeeded: true, Text: *note}
}

func toperationToBindingError(err error) types.Error {
	var failure fakefault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fakefault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fakefault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fakefault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fakefault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fakefault.KindTimeout:
		return types.ErrorTimeout()
	case fakefault.KindCancelled:
		return types.ErrorCancelled()
	case fakefault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

type (
	tprocessRunResult  = cm.Result[witprocess.ErrorShape, uint32, witprocess.Error]
	tprocessReadResult = cm.Result[witprocess.ErrorShape, cm.Option[witprocess.Chunk], witprocess.Error]
	tprocessWaitResult = cm.Result[witprocess.ErrorShape, int32, witprocess.Error]
)

type tprocessTable struct {
	exec     *fakeprocess.Exec
	children map[uint32]*fakeprocess.Child
	dropped  []uint32
	next     uint32
}

func tprocessNewTable(faults *fakefault.Faults) *tprocessTable {
	return &tprocessTable{
		exec:     fakeprocess.NewExec(faults, ""),
		children: map[uint32]*fakeprocess.Child{},
	}
}

func (tb *tprocessTable) imports() process.Imports {
	return process.Imports{
		Run:  tb.run,
		Read: tb.read,
		Wait: tb.wait,
		Kill: func(handle uint32) { tb.children[handle].Kill() },
		Drop: func(handle uint32) { tb.dropped = append(tb.dropped, handle) },
	}
}

func (tb *tprocessTable) run(cmd witprocess.Command) (result tprocessRunResult) {
	started, err := tb.exec.Run(tprocessFakeCommand(cmd))
	if err != nil {
		result.SetErr(tprocessWitError(err))
		return result
	}
	tb.next++
	tb.children[tb.next] = started
	result.SetOK(tb.next)
	return result
}

func (tb *tprocessTable) read(handle uint32) (result tprocessReadResult) {
	chunk, found, _ := tb.children[handle].Read()
	switch {
	case !found:
		result.SetOK(cm.None[witprocess.Chunk]())
	case chunk.Stderr:
		result.SetOK(cm.Some(witprocess.ChunkStderr(cm.ToList(chunk.Data))))
	default:
		result.SetOK(cm.Some(witprocess.ChunkStdout(cm.ToList(chunk.Data))))
	}
	return result
}

func (tb *tprocessTable) wait(handle uint32) (result tprocessWaitResult) {
	exit, _ := tb.children[handle].Wait()
	result.SetOK(exit)
	return result
}

func tprocessFakeCommand(cmd witprocess.Command) (converted fakeprocess.Command) {
	converted = fakeprocess.Command{
		Template:  cmd.Template,
		Args:      cmd.Args.Slice(),
		Cwd:       cmd.CWD,
		Stdin:     cmd.Stdin.Value().Slice(),
		TimeoutMs: cmd.TimeoutMs.Some(),
	}
	for _, pair := range cmd.Env.Slice() {
		converted.Env = append(converted.Env, fakepair.Pair{Key: pair[0], Value: pair[1]})
	}
	return converted
}

func tprocessWitError(err error) types.Error {
	var failure fakefault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fakefault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fakefault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fakefault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fakefault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fakefault.KindTimeout:
		return types.ErrorTimeout()
	case fakefault.KindCancelled:
		return types.ErrorCancelled()
	case fakefault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func tsettingTableOf(source *fakesetting.Settings) setting.Imports {
	return setting.Imports{
		Get: func(key string) cm.Option[witsettings.JSON] {
			value, found := source.Get(key)
			if !found {
				return cm.None[witsettings.JSON]()
			}
			return cm.Some(witsettings.JSON(value))
		},
	}
}

type tspaceSpaceResult = cm.Result[witspaces.SpaceInfoShape, types.SpaceInfo, types.Error]

func tspaceTableOver(
	known []types.SpaceInfo,
	failure types.Error,
) space.Imports {
	return space.Imports{
		Get: func(id string) tspaceSpaceResult {
			index := slices.IndexFunc(known, func(info types.SpaceInfo) bool {
				return info.ID == id
			})
			if index < 0 {
				return cm.Err[tspaceSpaceResult](failure)
			}
			return cm.OK[tspaceSpaceResult](known[index])
		},
		List: func() cm.List[types.SpaceInfo] {
			return cm.ToList(known)
		},
	}
}

type (
	tstorageGetResult    = cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]
	tstorageSetResult    = cm.Result[witstorage.ErrorShape, uint64, witstorage.Error]
	tstorageDeleteResult = cm.Result[witstorage.Error, struct{}, witstorage.Error]
	tstorageListResult   = cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error]
)

func tstorageEncodeFault(err error) types.Error {
	var fault fakefault.Error
	if !errors.As(err, &fault) {
		return types.ErrorFailed(err.Error())
	}
	switch fault.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(fault.Message))
	case fakefault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(fault.Message))
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(fault.Message)
	case fakefault.KindInvalid:
		return types.ErrorInvalid(fault.Message)
	case fakefault.KindNotFound:
		return types.ErrorNotFound(fault.Message)
	case fakefault.KindConflict:
		return types.ErrorConflict(fault.Revision)
	case fakefault.KindTimeout:
		return types.ErrorTimeout()
	case fakefault.KindCancelled:
		return types.ErrorCancelled()
	case fakefault.KindFull:
		return types.ErrorFull()
	case fakefault.KindFailed:
		return types.ErrorFailed(fault.Message)
	}
	return types.ErrorFailed(fault.Message)
}

func tstorageTableOf(store *fakestorage.Storage) storage.Imports {
	return storage.Imports{
		Get: func(key string) tstorageGetResult {
			entry, found, err := store.Get(key)
			if err != nil {
				return cm.Err[tstorageGetResult](tstorageEncodeFault(err))
			}
			if !found {
				return cm.OK[tstorageGetResult](cm.None[witstorage.Entry]())
			}
			return cm.OK[tstorageGetResult](
				cm.Some(witstorage.Entry{Value: cm.ToList(entry.Value), Revision: entry.Revision}),
			)
		},
		Set: func(
			key string,
			value cm.List[uint8],
			ifRevision cm.Option[uint64],
		) tstorageSetResult {
			revision, err := store.Set(key, value.Slice(), ifRevision.Some())
			if err != nil {
				return cm.Err[tstorageSetResult](tstorageEncodeFault(err))
			}
			return cm.OK[tstorageSetResult](revision)
		},
		Delete: func(
			key string,
			ifRevision cm.Option[uint64],
		) tstorageDeleteResult {
			if err := store.Delete(key, ifRevision.Some()); err != nil {
				return cm.Err[tstorageDeleteResult](tstorageEncodeFault(err))
			}
			return cm.OK[tstorageDeleteResult](struct{}{})
		},
		List: func(prefix string) tstorageListResult {
			keys, err := store.List(prefix)
			if err != nil {
				return cm.Err[tstorageListResult](tstorageEncodeFault(err))
			}
			return cm.OK[tstorageListResult](cm.ToList(keys))
		},
	}
}

type (
	tthreadIdResult     = cm.Result[witthreads.ErrorShape, string, types.Error]
	tthreadListResult   = cm.Result[witthreads.ErrorShape, cm.List[types.ThreadInfo], types.Error]
	tthreadThreadResult = cm.Result[witthreads.ThreadInfoShape, types.ThreadInfo, types.Error]
	tthreadUnitResult   = cm.Result[types.Error, struct{}, types.Error]
)

func tthreadTableOver(store *fakethread.Threads) thread.Imports {
	return thread.Imports{
		Create: func(spec types.ThreadSpec) tthreadIdResult {
			id, err := store.Create(fakethread.ThreadSpec{
				SpaceID:  spec.SpaceID,
				Folder:   string(spec.Folder),
				Prompt:   spec.Prompt.Some(),
				Provider: spec.Provider.Some(),
			})
			if err != nil {
				return cm.Err[tthreadIdResult](tthreadToBindingError(err))
			}
			return cm.OK[tthreadIdResult](id)
		},
		List: func(folder types.FolderKey) tthreadListResult {
			listed, err := store.List(string(folder))
			if err != nil {
				return cm.Err[tthreadListResult](tthreadToBindingError(err))
			}
			infos := make([]types.ThreadInfo, 0, len(listed))
			for _, info := range listed {
				infos = append(infos, tthreadToBindingInfo(info))
			}
			return cm.OK[tthreadListResult](cm.ToList(infos))
		},
		Move: func(
			id string,
			folder types.FolderKey,
			prepare cm.Option[string],
			prepareValues cm.Option[types.JSON],
		) tthreadUnitResult {
			var values *string
			if held := prepareValues.Some(); held != nil {
				tthreadText := string(*held)
				values = &tthreadText
			}
			return tthreadToUnit(store.Move(id, string(folder), prepare.Some(), values))
		},
		Get: func(id string) tthreadThreadResult {
			info, err := store.Get(id)
			if err != nil {
				return cm.Err[tthreadThreadResult](tthreadToBindingError(err))
			}
			return cm.OK[tthreadThreadResult](tthreadToBindingInfo(info))
		},
		Post: func(
			id string,
			text string,
		) tthreadUnitResult {
			return tthreadToUnit(store.Post(id, text))
		},
		Delete: func(id string) tthreadUnitResult {
			return tthreadToUnit(store.Delete(id))
		},
	}
}

func tthreadToUnit(err error) tthreadUnitResult {
	if err != nil {
		return cm.Err[tthreadUnitResult](tthreadToBindingError(err))
	}
	return cm.OK[tthreadUnitResult](struct{}{})
}

func tthreadToBindingError(err error) types.Error {
	var failure fakefault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fakefault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fakefault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fakefault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fakefault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fakefault.KindTimeout:
		return types.ErrorTimeout()
	case fakefault.KindCancelled:
		return types.ErrorCancelled()
	case fakefault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func tthreadToBindingInfo(info fakethread.ThreadInfo) (bound types.ThreadInfo) {
	bound = types.ThreadInfo{
		ID:         info.ID,
		SpaceID:    info.SpaceID,
		FolderID:   tthreadToOption(info.FolderID),
		Title:      info.Title,
		Provider:   info.Provider,
		State:      tthreadToBindingState(info.State),
		LastTurn:   cm.None[types.TurnInfo](),
		MoveFailed: tthreadToOption(info.MoveFailed),
	}
	if info.PendingMove != nil {
		bound.PendingMove = cm.Some(types.FolderKey(*info.PendingMove))
	}
	if info.LastTurn != nil {
		bound.LastTurn = cm.Some(types.TurnInfo{ID: info.LastTurn.ID, Status: tthreadToBindingStatus(info.LastTurn.Status), Text: tthreadToOption(info.LastTurn.Text)})
	}
	return bound
}

func tthreadToOption(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}

func tthreadToBindingState(state string) types.ThreadState {
	switch state {
	case "ready":
		return types.ThreadStateReady
	case "running":
		return types.ThreadStateRunning
	case "failed":
		return types.ThreadStateFailed
	}
	return types.ThreadStatePending
}

func tthreadToBindingStatus(status string) types.TurnStatus {
	switch status {
	case "done":
		return types.TurnStatusDone
	case "failed":
		return types.TurnStatusFailed
	case "cancelled":
		return types.TurnStatusCancelled
	}
	return types.TurnStatusRunning
}

const (
	testSpace = "s1"
)

type testWorld struct {
	host   *fake.Host
	repo   *fake.Repo
	router *guest.Router
}

func newTestWorld(t *testing.T) *testWorld {
	t.Helper()
	host := fake.NewHost(t.TempDir())
	repo := fake.NewRepo(t)
	if err := host.Fs.Mkdir(repo.Dir()); err != nil {
		t.Fatalf("mirror repository: %v", err)
	}
	routes, err := app.Build(importsOver(host, repo))
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	return &testWorld{host: host, repo: repo, router: guest.NewRouter(routes)}
}

func importsOver(
	host *fake.Host,
	repo *fake.Repo,
) port.Imports {
	process := tprocessNewTable(host.Faults)
	process.exec = repo.Process()
	operations := &toperationHarness{host: host, drops: map[witoperations.Operation]int{}}
	spaces := []types.SpaceInfo{{ID: testSpace, Name: "One", Root: filepath.Dir(repo.Dir())}}
	return port.Imports{
		Call:       tcallTableOf(host.Calls),
		Clock:      tclockTableOver(host.Clock),
		Constraint: tconstraintTableOf(host.Constraints),
		Decoration: tdecorationTableOf(host.Decorations),
		Event:      teventTableOf(host.Events),
		Folder:     tfolderTableOver(host.Folders),
		Fs:         tfsTableOver(host.Fs),
		Log:        tlogTableOf(host.Log),
		Migration:  tmigrationTable(host.Migration),
		Net:        tnetTableOf(host.Net),
		Operation:  operations.imports(),
		Process:    process.imports(),
		Random:     random.Imports{Bytes: randomBytes()},
		Setting:    tsettingTableOf(host.Settings),
		Space:      tspaceTableOver(spaces, types.ErrorNotFound(testSpace)),
		Storage:    tstorageTableOf(host.Storage),
		Thread:     tthreadTableOver(host.Threads),
	}
}

func randomBytes() func(length uint64) cm.List[uint8] {
	var issued uint8
	return func(length uint64) cm.List[uint8] {
		issued++
		filled := make([]uint8, length)
		for index := range filled {
			filled[index] = issued
		}
		return cm.ToList(filled)
	}
}

func (w *testWorld) repoKey() string {
	return "repo:" + w.repo.Dir()
}

func (w *testWorld) seedFolder(
	t *testing.T,
	key string,
	path string,
	parent *string,
) (id string) {
	t.Helper()
	spec := fakefolder.FolderSpec{
		SpaceID: testSpace,
		Key:     key,
		Parent:  parent,
		Path:    &path,
		Style:   fakefolder.Style{Font: "text", Label: key, TitleFrom: "thread"},
		State:   fakefolder.FolderState{Phase: fakefolder.PhaseReady},
	}
	stored, err := w.host.Folders.Upsert(spec, nil)
	if err != nil {
		t.Fatalf("seed %s: %v", key, err)
	}
	return stored.ID
}

func (w *testWorld) seedRepo(t *testing.T) (id string) {
	t.Helper()
	return w.seedFolder(t, w.repoKey(), w.repo.Dir(), nil)
}

func (w *testWorld) seedWorktree(
	t *testing.T,
	branch string,
) (
	key string,
	id string,
) {
	t.Helper()
	path := filepath.Join(t.TempDir(), branch)
	w.repo.Git("worktree", "add", path, "-b", branch)
	repoKey := w.repoKey()
	key = repoKey + "/wt:" + path
	return key, w.seedFolder(t, key, path, &repoKey)
}

func worktreePath(key string) string {
	_, path, _ := strings.Cut(key, "/wt:")
	return path
}

type ownedRootsCase struct {
	name    string
	space   string
	folders []fakefolder.FolderSpec
	want    []string
	wantErr bool
}

func (tc ownedRootsCase) run(t *testing.T) {
	known := []types.SpaceInfo{{ID: "s1", Name: "One", Root: "/work/one"}, {ID: "s2", Name: "Two", Root: "/work/two"}, {ID: "s4", Name: "Four", Root: "/"}}
	store := fakefolder.NewFolders(fakefault.NewFaults(), t.TempDir())
	for _, spec := range tc.folders {
		if _, err := store.Upsert(spec, nil); err != nil {
			t.Fatal(err)
		}
	}
	roots := app.NewOwnedRoots(tspaceTableOver(known, types.ErrorNotFound("s3")), tfolderTableOver(store))
	got, err := roots.Roots(tc.space)
	if (err != nil) != tc.wantErr || !slices.Equal(got, tc.want) {
		t.Fatalf("roots = %v, err = %v", got, err)
	}
}

func TestOwnedRootsAddTheDirectoryOfEachWorktreeOutsideTheSpaceRoot(t *testing.T) {
	cases := []ownedRootsCase{
		{name: "no folders", space: "s1", want: []string{"/work/one"}},
		{name: "unknown Space", space: "s3", wantErr: true},
		{
			name:  "worktree outside the Space root adds its directory",
			space: "s1",
			folders: []fakefolder.FolderSpec{
				worktreeSpec("s1", "/work/one", "/home/.crowbar/spaces/s1/git/feat.1"),
				worktreeSpec("s1", "/work/one", "/work/one/inside"),
				worktreeSpec("s2", "/work/two", "/home/.crowbar/spaces/s2/git/other.1"),
			},
			want: []string{"/work/one", "/home/.crowbar/spaces/s1/git"},
		},
		{
			name:    "worktree below a Space rooted at the filesystem root adds nothing",
			space:   "s4",
			folders: []fakefolder.FolderSpec{worktreeSpec("s4", "/", "/work/feat.1")},
			want:    []string{"/"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func worktreeSpec(
	space string,
	root string,
	path string,
) fakefolder.FolderSpec {
	return fakefolder.FolderSpec{SpaceID: space, Key: "repo:" + root + "/wt:" + path, Path: &path}
}

func TestPortsAreBuiltOverTheirOwnHostTables(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	imports := importsOver(host, fake.NewRepo(t))
	cases := []struct {
		name string
		run  func(t *testing.T)
	}{
		{"the clock reads the clock table", func(t *testing.T) {
			if got := app.PortNow(imports); !got.Equal(host.Clock.Now()) {
				t.Fatalf("now = %v, want %v", got, host.Clock.Now())
			}
		}},
		{"names come from the random table", func(t *testing.T) {
			first, second := app.PortShortNames(imports)
			if first == "" || first == second {
				t.Fatalf("names = %q, %q", first, second)
			}
		}},
		{"the log writer reaches the log table", func(t *testing.T) {
			app.PortWarn(imports, "careful")
			if entries := host.Log.Entries(); len(entries) != 1 || entries[0].Message != "careful" {
				t.Fatalf("entries = %+v", entries)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func listThreadsText(
	t *testing.T,
	w *testWorld,
	call guest.Call,
) string {
	outcome, err := w.router.Tool("list_review_threads", call, "{}")
	if err != nil {
		t.Fatalf("list_review_threads: %v", err)
	}
	return outcome.Result.Text
}

func TestAgentToolsSeeWhatTheReviewPagePosted(t *testing.T) {
	w := newTestWorld(t)
	call := guest.Call{SpaceID: testSpace, FolderKey: w.repoKey(), OwnedFolder: "o1"}
	if text := listThreadsText(t, w, call); strings.Contains(text, "note") {
		t.Fatalf("before the post: %q", text)
	}
	if _, err := w.router.Action("git.review-post", call, reviewPost); err != nil {
		t.Fatalf("post: %v", err)
	}
	if text := listThreadsText(t, w, call); !strings.Contains(text, "note") {
		t.Fatalf("after the post: %q", text)
	}
}

func TestIdentityComesFromTheGitConfigOfTheCheckout(t *testing.T) {
	w := newTestWorld(t)
	w.repo.Git("config", "user.name", "Ana")
	w.repo.Git("config", "user.email", "ana@example.com")
	result, err := w.router.Action("git.identity", guest.Call{SpaceID: testSpace, CWD: w.repo.Dir()}, "")
	if err != nil || !strings.Contains(result.Value, "ana@example.com") {
		t.Fatalf("identity = %q, %v", result.Value, err)
	}
}

const reviewPost = `{"workspace":"o1","filePath":"README.md","lineNumber":10,"startLine":8,"endLine":12,"side":"left","author":"me","isAgent":false,"body":"note"}`

func listedThreads(
	t *testing.T,
	w *testWorld,
) int {
	call := guest.Call{SpaceID: testSpace, FolderKey: w.repoKey()}
	result, err := w.router.Action("git.review-list", call, `{"workspace":"o1"}`)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var listed []map[string]any
	if err = guest.DecodeJSON([]byte(result.Value), &listed); err != nil {
		t.Fatalf("payload %q: %v", result.Value, err)
	}
	return len(listed)
}

func TestReviewThreadsPostedThroughTheRouterAreStoredAndListed(t *testing.T) {
	w := newTestWorld(t)
	if got := listedThreads(t, w); got != 0 {
		t.Fatalf("before the post: %d threads", got)
	}
	call := guest.Call{SpaceID: testSpace, FolderKey: w.repoKey()}
	if _, err := w.router.Action("git.review-post", call, reviewPost); err != nil {
		t.Fatalf("post: %v", err)
	}
	if got := listedThreads(t, w); got != 1 {
		t.Fatalf("after the post: %d threads", got)
	}
}

func TestAddRepoRefusesAFolderOutsideTheSpace(t *testing.T) {
	w := newTestWorld(t)
	_, err := w.router.Action("git.add-repo", guest.Call{SpaceID: testSpace}, `{"path":"/elsewhere"}`)
	if guest.AsError(err).Kind != guest.KindRefused {
		t.Fatalf("err = %v, want refused", err)
	}
}

type rootsCase struct {
	name    string
	space   string
	want    []string
	wantErr bool
}

func (tc rootsCase) run(t *testing.T) {
	known := []types.SpaceInfo{{ID: "s1", Name: "One", Root: "/work/one"}, {ID: "s2", Name: "Two", Root: "/work/two"}}
	roots := app.NewSpaceRoots(tspaceTableOver(known, types.ErrorNotFound("s3")))
	got, err := roots.Roots(tc.space)
	if (err != nil) != tc.wantErr || !slices.Equal(got, tc.want) {
		t.Fatalf("roots = %v, err = %v", got, err)
	}
}

func TestSpaceRootsAreTheRootOfTheSpaceAskedFor(t *testing.T) {
	cases := []rootsCase{
		{name: "first Space", space: "s1", want: []string{"/work/one"}},
		{name: "second Space", space: "s2", want: []string{"/work/two"}},
		{name: "unknown Space", space: "s3", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type lockCase struct {
	name       string
	action     string
	wantLocked bool
}

func (tc lockCase) in(
	w *testWorld,
	call guest.Call,
	target view.Target,
) func(t *testing.T) {
	return func(t *testing.T) {
		if _, err := w.router.Action(tc.action, call, ""); err != nil {
			t.Fatalf("%s: %v", tc.action, err)
		}
		if got := writesDenied(w.host.Constraints.Rules(target)); got != tc.wantLocked {
			t.Fatalf("writes denied = %v, want %v", got, tc.wantLocked)
		}
	}
}

func writesDenied(rules []fakeconstraint.Constraint) bool {
	return slices.ContainsFunc(rules, func(rule fakeconstraint.Constraint) bool {
		return rule.On == "file-write" && rule.Effect == "deny"
	})
}

func TestLockActionsWriteAndLiftTheFolderConstraints(t *testing.T) {
	w := newTestWorld(t)
	w.seedRepo(t)
	key, id := w.seedWorktree(t, "feat")
	target := view.Target{Kind: view.TargetFolder, ID: id}
	call := guest.Call{SpaceID: testSpace, FolderKey: key, FolderID: id}
	cases := []lockCase{
		{"lock", "git.lock", true},
		{"unlock", "git.unlock", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.in(w, call, target))
	}
}

func TestSpaceOpenedReconcilesTheRepositoryFoldersOfTheSpace(t *testing.T) {
	w := newTestWorld(t)
	w.seedRepo(t)
	if err := w.router.Event(guest.Call{SpaceID: testSpace}, guest.Event{Name: "space.opened"}); err != nil {
		t.Fatalf("space.opened: %v", err)
	}
	if listed, err := w.host.Folders.List(testSpace); err != nil || len(listed) == 0 {
		t.Fatalf("folders = %v, %v", listed, err)
	}
}

type workingCase struct {
	name  string
	fault *fakefault.Error
	want  string
}

func (tc workingCase) run(t *testing.T) {
	w := newTestWorld(t)
	w.seedRepo(t)
	w.repo.Write("scratch.txt", "from disk\n")
	if err := w.host.Fs.Write(filepath.Join(w.repo.Dir(), "scratch.txt"), []byte("from fs")); err != nil {
		t.Fatalf("mirror file: %v", err)
	}
	if tc.fault != nil {
		w.host.Faults.Inject(fakefault.CallFsRead, *tc.fault, 1)
	}
	call := guest.Call{SpaceID: testSpace, FolderKey: w.repoKey(), CWD: w.repo.Dir()}
	result, err := w.router.Action("git.diff", call, `{"view":"sides","path":"scratch.txt"}`)
	if err != nil {
		t.Fatalf("sides: %v", err)
	}
	if got := newSide(t, result.Value); got != tc.want {
		t.Fatalf("sides = %s, want new %q", result.Value, tc.want)
	}
}

func newSide(
	t *testing.T,
	value string,
) string {
	var texts struct {
		New *string `json:"new"`
	}
	if err := guest.DecodeJSON([]byte(value), &texts); err != nil || texts.New == nil {
		t.Fatalf("sides = %s: %v", value, err)
	}
	return *texts.New
}

func TestWorkingSideFallsBackToGitWhenTheFsGrantDoesNotReach(t *testing.T) {
	cases := []workingCase{
		{"the fs grant reaches the file", nil, "from fs"},
		{"the fs refuses the read", faultOf(fakefault.KindDeniedRefused), "from disk\n"},
		{"the fs needs approval", faultOf(fakefault.KindDeniedNeedsApproval), "from disk\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func faultOf(kind fakefault.ErrorKind) *fakefault.Error {
	failure := fakefault.NewError(kind, "no grant")
	return &failure
}

type footerCase struct {
	name      string
	key       func(w *testWorld) string
	wantItems int
}

func (tc footerCase) run(t *testing.T) {
	w := newTestWorld(t)
	call := guest.Call{SpaceID: testSpace, FolderKey: tc.key(w), CWD: w.repo.Dir()}
	items := w.router.Slot("new-thread.footer", []guest.Call{call})
	if len(items) != 1 || len(items[0]) != tc.wantItems {
		t.Fatalf("items = %+v, want %d", items, tc.wantItems)
	}
}

func repositoryKey(w *testWorld) string {
	return w.repoKey()
}

func foreignKey(*testWorld) string {
	return "user:folder"
}

func TestBranchOutQueuesTheMoveOfTheThreadIntoANewWorktree(t *testing.T) {
	w := newTestWorld(t)
	turn := turn.TurnInfo{ID: "turn-1"}
	w.host.Threads.Seed(fakethread.ThreadInfo{ID: "t1", SpaceID: testSpace, State: "idle", LastTurn: &turn}, "")
	call := guest.Call{SpaceID: testSpace, FolderKey: w.repoKey(), ThreadID: "t1", CWD: w.repo.Dir()}
	if _, err := w.router.Tool("branch_out", call, `{"name":"feat-x"}`); err != nil {
		t.Fatalf("branch_out: %v", err)
	}
	moves := w.host.Threads.Moves()
	if len(moves) != 1 || moves[0].Prepare == nil {
		t.Fatalf("moves = %+v", moves)
	}
	if *moves[0].Prepare != "git.branch-out-cut" {
		t.Fatalf("prepare = %q", *moves[0].Prepare)
	}
}

func TestNewThreadFooterOffersTheBranchChoiceOnARepository(t *testing.T) {
	cases := []footerCase{
		{"a repository", repositoryKey, 1},
		{"a folder git does not own", foreignKey, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
