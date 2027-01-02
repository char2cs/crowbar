package stream_test

import (
	"context"
	"encoding/json"
	"slices"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model/decorationview"
	"github.com/char2cs/crowbar/api/internal/app/model/feedview"
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/app/model/spaceview"
	"github.com/char2cs/crowbar/api/internal/app/model/telemetryview"
	"github.com/char2cs/crowbar/api/internal/app/model/threadmapper"
	modelthreadview "github.com/char2cs/crowbar/api/internal/app/model/threadview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/artifact"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/feed"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerconversation "github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/work"
	"github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type fakeBus struct{}

func (fakeBus) Append(
	context.Context,
	event.Fact,
) error {
	return nil
}

func (fakeBus) Subscribe(
	context.Context,
	string,
	map[string]int64,
	func(ctx context.Context, fact event.Fact) error,
) error {
	return nil
}

func (fakeBus) Head(
	context.Context,
) (
	cursor journal.Cursor,
	err error,
) {
	return journal.Cursor{}, nil
}

type fakeRuns struct{}

func (fakeRuns) Viewed(string) {}

func (fakeRuns) Unviewed(
	context.Context,
	string,
) {
}

type fakeTree struct{}

func (fakeTree) Tree(
	_ context.Context,
	spaceID string,
) (
	snapshot reading.Snapshot,
	err error,
) {
	return reading.Snapshot{Tree: spaceview.Tree{Space: spaceID, Folders: []folderview.View{{ID: "f1", Space: spaceID}}}}, nil
}

type fakeThreads struct{}

func (fakeThreads) Get(
	context.Context,
	thread.ID,
) (
	info threadview.Info,
	err error,
) {
	return threadview.Info{}, nil
}

func (fakeThreads) InSpace(
	context.Context,
	string,
) (
	infos []threadview.Info,
	err error,
) {
	return nil, nil
}

type fakeOperations struct{}

func (fakeOperations) List(
	context.Context,
) (
	listed []operation.Operation,
	err error,
) {
	return nil, nil
}

func (fakeOperations) Get(
	context.Context,
	string,
) (
	held *operation.Operation,
	err error,
) {
	return &operation.Operation{}, nil
}

type fakeSpaces struct{}

func (fakeSpaces) List(
	context.Context,
) (
	listed []space.Space,
	err error,
) {
	return []space.Space{{ID: "s1", Name: "Alpha"}}, nil
}

type fakeRoots struct{ refused string }

func (f fakeRoots) Root(
	_ context.Context,
	key string,
) (
	root string,
	err error,
) {
	if key == f.refused {
		return "", problem.ErrNotFound
	}
	return "/" + key, nil
}

type fakeDirs map[string]string

func (f fakeDirs) Cwd(
	_ context.Context,
	id string,
) (
	string,
	error,
) {
	dir, found := f[id]
	if !found {
		return "", problem.ErrNotFound
	}
	return dir, nil
}

type recordingViewer struct {
	mu      sync.Mutex
	log     []string
	refusal error
}

func (v *recordingViewer) Watch(
	_ context.Context,
	id string,
	_ string,
) error {
	v.record("watch " + id)
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.refusal
}

func (v *recordingViewer) refuse(
	err error,
) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.refusal = err
}

func (v *recordingViewer) Unwatch(
	key string,
) {
	v.record("unwatch " + key)
}

func (v *recordingViewer) record(
	entry string,
) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.log = append(v.log, entry)
}

func (v *recordingViewer) entries() []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return slices.Clone(v.log)
}

type recordingDocs struct{ recordingViewer }

func (d *recordingDocs) WatchFile(
	path string,
) error {
	d.record("watch " + path)
	return nil
}

func (d *recordingDocs) UnwatchFile(
	path string,
) {
	d.record("unwatch " + path)
}

type fakeAdmitter struct{}

func (fakeAdmitter) Admit(
	_ context.Context,
	path string,
) error {
	if path != "/h/notes.md" {
		return problem.New(problem.Forbidden, "not a host document")
	}
	return nil
}

type fakeDiagnostics struct{}

func (fakeDiagnostics) Release(
	context.Context,
	string,
) {
}

func (fakeDiagnostics) DiagnosticsSnapshot(
	string,
) []lsp.Diagnostic {
	return nil
}

func wireAt(
	second int,
) time.Time {
	return time.Date(2026, 12, 22, 12, 0, second, 0, time.UTC)
}

type wireSpaces struct{}

func (wireSpaces) List(
	context.Context,
) (
	listed []space.Space,
	err error,
) {
	return []space.Space{
		{ID: "s1", Name: "Alpha", Root: "/h/alpha", Icon: space.Icon{Emoji: "A"}, Theme: `{"opacity":0.5}`, Order: 1},
		{ID: "s2", Name: "Beta", Root: "/h/beta", Icon: space.Icon{HasImage: true, ImageVersion: 3}, Order: 2},
	}, nil
}

type wireTree struct{ reading.Reader }

func (wireTree) Tree(
	_ context.Context,
	spaceID string,
) (
	snapshot reading.Snapshot,
	err error,
) {
	user := folder.Folder{ID: "f-user", Space: spaceID, Order: 1, Path: "/h/alpha/notes", State: folder.Ready(), Rev: 1}
	user.Style = style.Style{Icon: "folder", Label: "Notes", Subtext: "drafts"}
	owned := folder.Folder{ID: "f-owned", Space: spaceID, Parent: "f-user", Order: 2, OwnerKey: "wt-1", Rev: 3}
	owned.State = folder.State{Kind: folder.StateFailed, Operation: "op-git", Reason: "worktree add failed"}
	denied := folder.Folder{ID: "f-denied", Space: spaceID, Order: 3, OwnerKey: "wt-2", State: folder.Busy("op-git"), Detached: true, Rev: 2}
	deny := folderview.WriteDenyView{Denied: true, Reason: "the branch is checked out elsewhere"}
	return reading.Snapshot{
		Rev:     7,
		Offsets: structure.ReadOffsets{Folders: 5, Threads: 8},
		Tree: spaceview.Tree{
			Space: spaceID,
			Folders: []folderview.View{
				folderview.ViewOf(folder.Restore(user, folder.UserOwner(), ""), folderview.Facts{}),
				folderview.ViewOf(folder.Restore(owned, folder.ExtensionOwner("git"), "t-ready"), folderview.Facts{Enabled: true}),
				folderview.ViewOf(folder.Restore(denied, folder.ExtensionOwner("git"), ""), folderview.Facts{WriteDeny: deny}),
			},
			Threads: []folderview.ThreadView{
				folderview.ThreadViewOf("t-ready", folder.Placement{Folder: "f-user", Order: 1}),
				folderview.ThreadViewOf("t-pending", folder.Placement{ParentThread: "t-ready", Order: 2}),
				folderview.ThreadViewOf("t-failed", folder.Placement{Order: 3}),
			},
		},
	}, nil
}

type wireInfos struct{}

func (wireInfos) Get(
	_ context.Context,
	id thread.ID,
) (
	info threadview.Info,
	err error,
) {
	info = threadview.Info{ID: id, SpaceID: "s1", Title: "count to ten", Provider: "claude", CreatedAt: wireAt(1)}
	switch id {
	case "t-ready":
		info.State, info.LiveRunnerID = threadview.Ready, "run-1"
		info.LastTurn = &threadview.Turn{ID: "turn-1", Status: threadview.TurnDone, Text: "ten"}
	case "t-pending":
		info.State, info.PendingMove = threadview.Pending, "wt-1"
	default:
		info.State, info.MoveFailed = threadview.Failed, "the folder is gone"
		info.LastTurn = &threadview.Turn{ID: "turn-2", Status: threadview.TurnFailed}
	}
	return info, nil
}

func (w wireInfos) InSpace(
	ctx context.Context,
	_ string,
) (
	infos []threadview.Info,
	err error,
) {
	for _, id := range []thread.ID{"t-failed", "t-pending", "t-ready"} {
		info, err := w.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	return infos, nil
}

type wireOperations struct{}

func (wireOperations) List(
	context.Context,
) (
	listed []operation.Operation,
	err error,
) {
	failure := problem.Problem{Code: problem.Unavailable, Message: "the provider did not start"}
	create := operation.Operation{ID: "op-create", Kind: operation.ThreadCreate, Label: "New chat", Space: "s1", Folder: "f-user", Thread: "t-failed"}
	create.State, create.Error, create.Origin = operation.Failed, &failure, event.UserOrigin()
	create.Lease, create.Version, create.Attempt = operation.Lease{Until: wireAt(30)}, 3, 1
	create.CreatedAt, create.UpdatedAt = wireAt(1), wireAt(2)
	remove := create
	remove.ID, remove.Kind, remove.Label = "op-delete", "space.delete", "Delete Beta"
	remove.Space, remove.Folder, remove.Thread, remove.Dismissed = "s2", "", "", true
	remove.CreatedAt, remove.UpdatedAt = wireAt(3), wireAt(4)
	git, err := gitOperation(failure)
	if err != nil {
		return nil, err
	}
	return []operation.Operation{create, remove, git}, nil
}

func gitOperation(
	failure problem.Problem,
) (
	held operation.Operation,
	err error,
) {
	origin, err := event.NewOrigin(event.OriginKindPage, "git")
	if err != nil {
		return operation.Operation{}, err
	}
	return operation.Operation{
		ID: "op-git", Kind: "git.worktree-add", Label: "Add worktree", Space: "s1", Folder: "f-owned",
		State: operation.Running, Origin: origin, Action: &call.Action{ID: "add"},
		Items: []operation.Item{
			{ID: "fetch", Label: "Fetch", State: operation.Succeeded},
			{ID: "checkout", Label: "Check out", State: operation.Failed, Error: &failure},
		},
		Lease: operation.Lease{Until: wireAt(40)}, Version: 2, Attempt: 2, CreatedAt: wireAt(4), UpdatedAt: wireAt(5),
	}, nil
}

func wireThreads() usecase.Usecase {
	return usecase.Usecase{Feeds: wireFeeds{}, Artifacts: wireArtifacts{}, Reads: wireReads{}}
}

type wireFeeds struct{ feed.Feed }

func (wireFeeds) Subscribe(
	_ context.Context,
	id string,
	_ int64,
	_ int64,
) (
	frames <-chan feedview.Frame,
	err error,
) {
	if id == "c3" {
		return nil, problem.ErrNotFound
	}
	held := wireFeed(id)
	queued := make(chan feedview.Frame, len(held))
	for _, frame := range held {
		queued <- frame
	}
	close(queued)
	return queued, nil
}

func wireFeed(
	id string,
) []feedview.Frame {
	if id == "c2" {
		return []feedview.Frame{{Type: "overflow", Seq: 2}}
	}
	if id != "c1" {
		return nil
	}
	said := &row.Row{ChatID: id, Seq: 3, Kind: row.KindUserMessage, TurnID: "turn-1", At: wireAt(6), Body: []byte(`{"text":"count to ten"}`)}
	answered := &row.Row{ChatID: id, Seq: 4, Kind: row.KindAssistantText, TurnID: "turn-1", Scope: "sub-1", At: wireAt(7), Body: []byte(`{"text":"ten"}`), Trimmed: []string{"text"}}
	return []feedview.Frame{
		{Row: said},
		{Type: "ready", Seq: 3},
		{Delta: &ledger.Delta{ID: "m1", TurnID: "turn-1", Scope: "sub-1", Stream: "answer", N: 1, Text: "te", Replace: true}},
		{Row: answered, From: 2, Earlier: &work.Earlier{Steps: 7, Since: answered.At}},
		{Type: "deleted"},
	}
}

type wireArtifacts struct{ artifact.Artifact }

const wireReport = `{"Source":"claude",
	"Context":{"CapacityTokens":200000,"UsedTokens":5000,"UsedPercent":2.5,"RemainingPercent":97.5},
	"RateLimits":[{"ID":"5h","Label":"5 hours","UsedPercent":2.5,"ResetsAt":"2026-12-22T12:00:50Z"}],
	"Cost":{"TotalUSD":0.25,"APIDurationMS":1200},
	"Model":{"ID":"m-1","DisplayName":"Model One"}}`

func (wireArtifacts) Telemetry(
	_ context.Context,
	id string,
) (
	view telemetryview.View,
	found bool,
) {
	report := agent.Telemetry{ObservedAt: wireAt(8)}
	if id != "c1" || json.Unmarshal([]byte(wireReport), &report) != nil {
		return view, false
	}
	return threadmapper.TelemetryView(report), true
}

type wireReads struct{ read.Read }

func (wireReads) Snapshot(
	_ context.Context,
	id string,
) (
	view modelthreadview.View,
	err error,
) {
	if id != "c1" {
		return view, problem.ErrNotFound
	}
	held := chat.Chat{ID: id, Title: "count to ten", Model: "m-1", Effort: "high", Surface: "chat", ProviderID: "claude", CreatedAt: wireAt(1)}
	held.PermissionLevel, held.PermissionLevelExplicit = "ask", true
	return modelthreadview.ViewOf(held, modelthreadview.Facts{
		Space:        "s1",
		Working:      true,
		Version:      9,
		Phase:        "working",
		LiveRunner:   &modelthreadview.RunnerFacts{ID: "run-1", ProviderID: "claude", TerminalSession: "term-1", LaunchModel: "m-1", LaunchEffort: "high"},
		Conversation: ledgerconversation.Conversation{Provider: "claude", SessionID: "sess-1", State: "bound"},
		PendingMove:  &move.Move{RequestID: "req-1", To: "f-user", Label: "Notes"},
	}), nil
}

type wireDiagnostics struct{ released recordingViewer }

func (d *wireDiagnostics) Release(
	_ context.Context,
	cwd string,
) {
	d.released.record("release " + cwd)
}

func (d *wireDiagnostics) DiagnosticsSnapshot(
	cwd string,
) []lsp.Diagnostic {
	if cwd != "/w" {
		return nil
	}
	return []lsp.Diagnostic{{
		FilePath: "/w/a.go",
		Range:    span.Range{Start: span.Position{Line: 1, Character: 2}, End: span.Position{Line: 1, Character: 5}},
		Severity: "error",
		Message:  "undefined: x",
		Source:   "compiler",
		Code:     "UndeclaredName",
	}}
}

type wireDecorations struct{}

func (wireDecorations) Snapshot(
	_ context.Context,
	spaceID string,
) (
	view decorationview.SnapshotView,
	err error,
) {
	placed, err := wireDecorationPlacements()
	if err != nil {
		return view, err
	}
	view.Revision = 4
	for _, one := range placed {
		items, err := json.Marshal([]wireItem{one.item})
		if err != nil {
			return view, err
		}
		view.Entries = append(view.Entries, decorationview.EntryView{
			Owner: "git", Space: spaceID, TargetKind: "thread", TargetID: "t-ready", Surface: one.surface,
			Items: items,
		})
	}
	return view, nil
}

func (w wireTree) ShownFolder(
	ctx context.Context,
	spaceID string,
	id string,
) (
	folderview.View,
	bool,
	error,
) {
	snapshot, err := w.Tree(ctx, spaceID)
	for _, view := range snapshot.Tree.Folders {
		if view.ID == id {
			return view, true, err
		}
	}
	return folderview.View{}, false, err
}

func (w wireTree) ShownThread(
	ctx context.Context,
	spaceID string,
	id string,
) (
	folderview.ThreadView,
	bool,
	error,
) {
	snapshot, err := w.Tree(ctx, spaceID)
	for _, view := range snapshot.Tree.Threads {
		if view.Thread == id {
			return view, true, err
		}
	}
	return folderview.ThreadView{}, false, err
}
