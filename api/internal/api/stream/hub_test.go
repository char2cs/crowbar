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

	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"

	"github.com/char2cs/crowbar/api/internal/app/model/folderview"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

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
		RowPlaces:        fakeRows{},
		ThreadFiles:      &recordingViewer{},
		SpaceFiles:       &recordingViewer{},
		RowFiles:         &recordingViewer{},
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

func emitted(
	id string,
	spaceID string,
) event.Fact {
	return event.Fact{ID: id, Name: "git.review-changed", Target: "git", Space: spaceID, Payload: []byte(`{"thread":"` + id + `"}`)}
}

func extensionEvent(
	scope string,
	id string,
) wire.Frame {
	return wire.Frame{
		T:     wire.FrameSignal,
		Scope: scope,
		Kind:  wire.SignalExtensionEvent,
		ID:    "git",
		Data:  json.RawMessage(`{"name":"git.review-changed","payload":{"thread":"` + id + `"}}`),
	}
}

func (c *wireClient) follow(
	scope string,
) {
	c.send(wire.OpSub, scope)
	for c.frame().T != wire.FrameSynced {
		continue
	}
}

type extensionEventCase struct {
	name  string
	sent  []event.Fact
	here  []wire.Frame
	there []wire.Frame
}

func requireFrames(
	t *testing.T,
	client *wireClient,
	wants []wire.Frame,
) {
	t.Helper()
	for _, want := range wants {
		assert.Equal(t, want, client.frame())
	}
}

func runExtensionEventCase(
	t *testing.T,
	tt extensionEventCase,
) {
	t.Helper()
	rig := newWireRig(t)
	here, there := rig.connect(), rig.connect()
	here.next()
	there.next()
	here.follow("spaces")
	here.follow("space:s1")
	there.follow("space:s2")

	for _, fact := range tt.sent {
		require.NoError(t, rig.bus.Append(t.Context(), fact))
	}

	requireFrames(t, here, tt.here)
	requireFrames(t, there, tt.there)
}

func TestNewHub_AnExtensionEventReachesItsSpaceOnly(t *testing.T) {
	tests := []extensionEventCase{
		{
			name:  "two events arrive in order and another space receives neither",
			sent:  []event.Fact{emitted("a", "s1"), emitted("b", "s1"), emitted("end", "s2")},
			here:  []wire.Frame{extensionEvent("space:s1", "a"), extensionEvent("space:s1", "b")},
			there: []wire.Frame{extensionEvent("space:s2", "end")},
		},
		{
			name:  "an event with no space reaches no scope",
			sent:  []event.Fact{emitted("lost", ""), emitted("end", "s2"), emitted("last", "s1")},
			here:  []wire.Frame{extensionEvent("space:s1", "last")},
			there: []wire.Frame{extensionEvent("space:s2", "end")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runExtensionEventCase(t, tt)
		})
	}
}

func TestNewHub_ALookAgainFileSignalClosesTheHeldScope(t *testing.T) {
	tests := []struct {
		name     string
		scope    string
		target   string
		released func(rig *wireRig) []string
	}{
		{"the files of a thread", "files:t1", "t1", func(rig *wireRig) []string { return rig.threads.entries() }},
		{"an open document", "doc:/h/notes.md", "/h/notes.md", func(rig *wireRig) []string { return rig.docs.entries() }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newWireRig(t)
			c := rig.connect()
			c.next()
			c.subscribe(tt.scope)

			rig.bus.Signal(event.Signal{Name: event.FsChanged, Target: tt.target, Revision: 9})

			assert.Equal(t, wire.Closed(tt.scope, wire.ReasonResync, nil), c.frame())
			assert.Contains(t, tt.released(rig), "unwatch "+tt.target)
			c.subscribe(tt.scope)
		})
	}
}

type gatedViewer struct {
	recordingViewer
	once    sync.Once
	entered chan struct{}
	release chan struct{}
}

func (v *gatedViewer) Watch(
	ctx context.Context,
	id string,
	key string,
) error {
	v.once.Do(func() {
		close(v.entered)
		<-v.release
	})
	return v.recordingViewer.Watch(ctx, id, key)
}

func newGatedRig(
	t *testing.T,
	threads *gatedViewer,
) *wireRig {
	t.Helper()
	held := newWireBus(t)
	hub, err := stream.NewHub(t.Context(), stream.Config{
		Bus:              held,
		Runs:             fakeRuns{},
		Tree:             wireTree{},
		ExtensionThreads: wireInfos{},
		OperationLister:  wireOperations{},
		OperationReader:  fakeOperations{},
		SpaceLister:      wireSpaces{},
		ThreadDirs:       fakeDirs{"t1": "/w"},
		SpaceRoots:       fakeRoots{},
		RowPlaces:        fakeRows{},
		ThreadFiles:      threads,
		SpaceFiles:       &recordingViewer{},
		RowFiles:         &recordingViewer{},
		DocumentAdmitter: fakeAdmitter{},
		DocumentWatcher:  &recordingDocs{},
		Diagnostics:      &wireDiagnostics{},
		Threads:          wireThreads(),
	})
	require.NoError(t, err)
	deadline, cancel := context.WithTimeout(t.Context(), wireDeadline)
	t.Cleanup(cancel)
	return &wireRig{t: t, bus: held, hub: hub, done: deadline.Done()}
}

func TestNewHub_ALookAgainStopsAFileScopeThatIsStillStarting(t *testing.T) {
	threads := &gatedViewer{entered: make(chan struct{}), release: make(chan struct{})}
	rig := newGatedRig(t, threads)
	c := rig.connect()
	c.next()
	c.send(wire.OpSub, "files:t1")
	<-threads.entered

	rig.bus.Signal(event.Signal{Name: event.FsChanged, Target: "t1", Revision: 9})
	require.Equal(t, wire.Closed("files:t1", wire.ReasonResync, nil), c.frame())
	close(threads.release)

	require.Eventually(t, func() bool {
		return slices.Contains(threads.entries(), "unwatch t1")
	}, wireDeadline, time.Millisecond)
	c.subscribe("files:t1")
}

func (f fakeTree) ShownFolder(
	context.Context,
	string,
	string,
) (
	folderview.View,
	bool,
	error,
) {
	return folderview.View{}, false, nil
}

func (f fakeTree) ShownThread(
	context.Context,
	string,
	string,
) (
	folderview.ThreadView,
	bool,
	error,
) {
	return folderview.ThreadView{}, false, nil
}

type fakeRows struct{}

func (fakeRows) RowPlace(
	context.Context,
	string,
) (
	folderplace.Place,
	error,
) {
	return folderplace.Place{}, problem.New(problem.NotFound, "no such row")
}
