package stream_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/model/threadmapper"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/artifact"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/feed"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerconversation "github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/lsp"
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
	return reading.Snapshot{Tree: model.TreeView{Space: spaceID, Folders: []model.FolderView{{ID: "f1", Space: spaceID}}}}, nil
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
	mu  sync.Mutex
	log []string
}

func (v *recordingViewer) Watch(
	_ context.Context,
	id string,
	_ string,
) error {
	v.record("watch " + id)
	return nil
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

func serveHub(
	t *testing.T,
) (
	conn *websocket.Conn,
) {
	t.Helper()
	hub, err := stream.NewHub(t.Context(), stream.Config{
		Bus:              fakeBus{},
		Runs:             fakeRuns{},
		Tree:             fakeTree{},
		ExtensionThreads: fakeThreads{},
		OperationLister:  fakeOperations{},
		OperationReader:  fakeOperations{},
		SpaceLister:      fakeSpaces{},
		ThreadDirs:       fakeDirs{},
		SpaceRoots:       fakeRoots{refused: "gone"},
		ThreadFiles:      &recordingViewer{},
		SpaceFiles:       &recordingViewer{},
		DocumentAdmitter: fakeAdmitter{},
		DocumentWatcher:  &recordingDocs{},
		Diagnostics:      fakeDiagnostics{},
	})
	require.NoError(t, err)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/v1/stream", stream.NewHandler(hub).Stream)
	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)
	conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/v1/stream", nil)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestNewHub_RoutesEachScopeThroughTheWiredSources(t *testing.T) {
	tests := []struct {
		name    string
		scope   string
		kinds   []string
		scopes  []string
		refused problem.Code
	}{
		{"spaces lists the spaces", "spaces", []string{wire.FrameEntity, wire.FrameSynced}, []string{"spaces", "spaces"}, ""},
		{"space reads the tree", "space:s1", []string{wire.FrameEntity, wire.FrameSynced}, []string{"space:s1", "space:s1"}, ""},
		{"lsp of a space with nothing held is synced empty", "lsp:s1", []string{wire.FrameSynced}, []string{"lsp:s1"}, ""},
		{"lsp refuses an unknown id", "lsp:gone", []string{wire.FrameClosed}, []string{"lsp:gone"}, problem.NotFound},
		{"files gate refuses a key with no root", "files:gone", []string{wire.FrameClosed}, []string{"files:gone"}, problem.NotFound},
		{"files of a known key is synced empty", "files:kept", []string{wire.FrameSynced}, []string{"files:kept"}, ""},
		{"doc gate refuses another document", "doc:/h/other.md", []string{wire.FrameClosed}, []string{"doc:/h/other.md"}, problem.Forbidden},
		{"doc of the host document is synced empty", "doc:/h/notes.md", []string{wire.FrameSynced}, []string{"doc:/h/notes.md"}, ""},
		{"an unknown scope is refused", "projects", []string{wire.FrameClosed}, []string{"projects"}, problem.InvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := serveHub(t)
			var ready wire.Frame
			require.NoError(t, conn.ReadJSON(&ready))
			require.Equal(t, wire.FrameReady, ready.T)

			require.NoError(t, conn.WriteJSON(wire.Request{Op: wire.OpSub, Scope: tt.scope}))
			kinds, scopes, last := readFrames(t, conn, len(tt.kinds))

			assert.Equal(t, tt.kinds, kinds)
			assert.Equal(t, tt.scopes, scopes)
			assertRefusal(t, last, tt.refused)
		})
	}
}

func assertRefusal(
	t *testing.T,
	last wire.Frame,
	refused problem.Code,
) {
	t.Helper()
	if refused == "" {
		assert.Nil(t, last.Problem)
		return
	}
	require.NotNil(t, last.Problem)
	assert.Equal(t, wire.ReasonRefused, last.Reason)
	assert.Equal(t, refused, last.Problem.Code)
}

func readFrames(
	t *testing.T,
	conn *websocket.Conn,
	count int,
) (
	kinds []string,
	scopes []string,
	last wire.Frame,
) {
	t.Helper()
	for range count {
		require.NoError(t, conn.ReadJSON(&last))
		kinds, scopes = append(kinds, last.T), append(scopes, last.Scope)
	}
	return kinds, scopes, last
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
		{ID: "s1", Name: "Alpha", Root: "/h/alpha", Icon: space.Icon{Emoji: "A"}, Order: 1},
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
	deny := model.FolderWriteDenyView{Denied: true, Reason: "the branch is checked out elsewhere"}
	return reading.Snapshot{
		Rev:     7,
		Offsets: structure.ReadOffsets{Folders: 5, Threads: 8},
		Tree: model.TreeView{
			Space: spaceID,
			Folders: []model.FolderView{
				model.FolderViewOf(folder.Restore(user, folder.UserOwner(), ""), model.FolderFacts{}),
				model.FolderViewOf(folder.Restore(owned, folder.ExtensionOwner("git"), "t-ready"), model.FolderFacts{Enabled: true}),
				model.FolderViewOf(folder.Restore(denied, folder.ExtensionOwner("git"), ""), model.FolderFacts{WriteDeny: deny}),
			},
			Threads: []model.TreeThreadView{
				model.TreeThreadViewOf("t-ready", folder.Placement{Folder: "f-user", Order: 1}),
				model.TreeThreadViewOf("t-pending", folder.Placement{ParentThread: "t-ready", Order: 2}),
				model.TreeThreadViewOf("t-failed", folder.Placement{Order: 3}),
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
	frames <-chan model.FeedFrameView,
	err error,
) {
	if id == "c3" {
		return nil, problem.ErrNotFound
	}
	held := wireFeed(id)
	queued := make(chan model.FeedFrameView, len(held))
	for _, frame := range held {
		queued <- frame
	}
	close(queued)
	return queued, nil
}

func wireFeed(
	id string,
) []model.FeedFrameView {
	if id == "c2" {
		return []model.FeedFrameView{{Type: "overflow", Seq: 2}}
	}
	if id != "c1" {
		return nil
	}
	said := &row.Row{ChatID: id, Seq: 3, Kind: row.KindUserMessage, TurnID: "turn-1", At: wireAt(6), Body: []byte(`{"text":"count to ten"}`)}
	answered := &row.Row{ChatID: id, Seq: 4, Kind: row.KindAssistantText, TurnID: "turn-1", Scope: "sub-1", At: wireAt(7), Body: []byte(`{"text":"ten"}`), Trimmed: []string{"text"}}
	return []model.FeedFrameView{
		{Row: said},
		{Type: "ready", Seq: 3},
		{Delta: &ledger.Delta{ID: "m1", TurnID: "turn-1", Scope: "sub-1", Stream: "answer", N: 1, Text: "te", Replace: true}},
		{Row: answered, From: 2},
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
	view model.ThreadTelemetryView,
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
	view model.ThreadView,
	err error,
) {
	if id != "c1" {
		return view, problem.ErrNotFound
	}
	held := chat.Chat{ID: id, Title: "count to ten", Model: "m-1", Effort: "high", Surface: "chat", ProviderID: "claude", CreatedAt: wireAt(1)}
	held.PermissionLevel, held.PermissionLevelExplicit = "ask", true
	return model.ThreadViewOf(held, model.ThreadFacts{
		Space:        "s1",
		Working:      true,
		Version:      9,
		Phase:        "working",
		LiveRunner:   &model.ThreadRunnerFacts{ID: "run-1", ProviderID: "claude", TerminalSession: "term-1", LaunchModel: "m-1", LaunchEffort: "high"},
		Conversation: ledgerconversation.Conversation{Provider: "claude", SessionID: "sess-1", State: "bound"},
		PendingMove:  &move.Move{RequestID: "req-1", To: "f-user", Label: "Notes"},
	}), nil
}

func TestNewHub_SpacesFollowSpaceAndExtensionFacts(t *testing.T) {
	tests := []struct {
		name string
		fact event.Fact
		want wire.Frame
	}{
		{
			name: "a changed space",
			fact: event.Fact{Name: event.SpaceChanged, Target: "s1", Space: "s1", Source: "space", Seq: 100},
			want: wire.Frame{T: wire.FrameEntity, Scope: "spaces", Kind: "space", ID: "s1", Data: json.RawMessage(`{"id":"s1","name":"Alpha","root":"/h/alpha","order":1,"avatarEmoji":"A"}`)},
		},
		{
			name: "a deleted space",
			fact: event.Fact{Name: event.SpaceDeleted, Target: "s2", Space: "s2", Source: "space", Seq: 101},
			want: wire.Frame{T: wire.FrameEntity, Scope: "spaces", Kind: "space", ID: "s2", Gone: true},
		},
		{
			name: "a changed extension",
			fact: event.Fact{Name: event.ExtensionChanged, Target: "git", Source: "extension", Seq: 1, Payload: []byte(`{"id":"git","state":"disabled","version":"2"}`)},
			want: wire.Frame{T: wire.FrameSignal, Scope: "spaces", Kind: "extension.changed", ID: "git", Data: json.RawMessage(`{"id":"git","state":"disabled","version":"2"}`)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newWireRig(t)
			c := rig.connect()
			c.next()
			c.send(wire.OpSub, "spaces")
			c.next()
			c.next()
			c.next()

			rig.inject(tt.fact)

			var got wire.Frame
			require.NoError(t, json.Unmarshal(c.next(), &got))
			assert.Equal(t, tt.want, got)
		})
	}
}

func (c *wireClient) settle() {
	c.send("gossip", "")
	c.next()
}

func (c *wireClient) frame() (
	got wire.Frame,
) {
	require.NoError(c.rig.t, json.Unmarshal(c.next(), &got))
	return got
}

func (c *wireClient) subscribe(
	scope string,
) {
	c.send(wire.OpSub, scope)
	got := c.frame()
	require.Equal(c.rig.t, wire.FrameSynced, got.T, "%s: %+v", scope, got)
}

func TestNewHub_WatchesTheFilesOfAKeyWhileAnyoneHoldsIt(t *testing.T) {
	rig := newWireRig(t)
	first, second := rig.connect(), rig.connect()
	first.next()
	second.next()
	first.subscribe("files:t1")
	second.subscribe("files:t1")
	assert.Equal(t, []string{"watch t1"}, rig.threads.entries())

	first.send(wire.OpUnsub, "files:t1")
	first.settle()
	assert.Equal(t, []string{"watch t1"}, rig.threads.entries())

	second.send(wire.OpUnsub, "files:t1")
	second.settle()
	assert.Equal(t, []string{"watch t1", "unwatch t1"}, rig.threads.entries())
	assert.Equal(t, []string{"unwatch t1"}, rig.spaces.entries())
}

func TestNewHub_AFileChangeReachesFilesOnly(t *testing.T) {
	rig := newWireRig(t)
	files, tree := rig.connect(), rig.connect()
	files.next()
	tree.next()
	files.subscribe("files:t1")
	tree.send(wire.OpSub, "space:s1")
	for tree.frame().T != wire.FrameSynced {
		continue
	}

	rig.bus.Signal(event.Signal{Name: event.FsChanged, Target: "t1", Revision: 3, Payload: []byte(`{"type":"created","authority":"workspace","path":"a.go","wsId":"t1"}`)})

	got := files.frame()
	assert.Equal(t, wire.Frame{
		T:     wire.FrameSignal,
		Scope: "files:t1",
		Kind:  wire.SignalFileChange,
		Data:  json.RawMessage(`{"type":"created","authority":"workspace","path":"a.go","wsId":"t1"}`),
	}, got)

	require.NoError(t, rig.bus.Append(t.Context(), event.Fact{ID: "e1", Name: event.FolderDeleted, Target: "f1", Space: "s1"}))
	assert.Equal(t, "f1", tree.frame().ID)
}

func TestNewHub_FollowsAnOpenDocumentOnDisk(t *testing.T) {
	rig := newWireRig(t)
	c := rig.connect()
	c.next()
	c.subscribe("doc:/h/notes.md")

	rig.bus.Signal(event.Signal{Name: event.FsChanged, Target: "/h/notes.md", Revision: 4, Payload: []byte(`{"type":"modified","authority":"host","path":"/h/notes.md","wsId":""}`)})

	assert.Equal(t, wire.Frame{
		T:     wire.FrameSignal,
		Scope: "doc:/h/notes.md",
		Kind:  wire.SignalFileChange,
		Data:  json.RawMessage(`{"type":"modified","authority":"host","path":"/h/notes.md","wsId":""}`),
	}, c.frame())

	c.send(wire.OpUnsub, "doc:/h/notes.md")
	c.settle()
	assert.Equal(t, []string{"watch /h/notes.md", "unwatch /h/notes.md"}, rig.docs.entries())
}

func TestNewHub_ReleasesTheServersOfADirectoryWithItsLastLspScope(t *testing.T) {
	rig := newWireRig(t)
	c := rig.connect()
	c.next()
	c.send(wire.OpSub, "lsp:t1")
	c.next()
	c.next()
	c.send(wire.OpSub, "lsp:w")
	c.next()
	c.next()

	c.send(wire.OpUnsub, "lsp:t1")
	c.settle()
	assert.Empty(t, rig.diagnostics.released.entries())

	c.send(wire.OpUnsub, "lsp:w")
	c.settle()
	assert.Equal(t, []string{"release /w"}, rig.diagnostics.released.entries())
}
