package stream_test

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/log"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	decorationroute "github.com/char2cs/crowbar/api/internal/api/route/capability/decoration"
	folderroute "github.com/char2cs/crowbar/api/internal/api/route/resource/folder"
	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport"
	folderusecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/decorationwire"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	wireFile  = "testdata/wire.json"
	wireEpoch = "epoch-1"
	probeKey  = "/h/notes.md"

	wireDeadline = 10 * time.Second
	updateFlag   = "update-wire"
)

var errWireClosed = errors.New("socket closed")

type wireClock struct{}

func (wireClock) After(
	time.Duration,
) <-chan time.Time {
	return nil
}

func (wireClock) Now() (
	now time.Time,
) {
	return wireAt(0)
}

type wireSpaceIDs struct{}

func (wireSpaceIDs) Open(
	context.Context,
) (
	ids []string,
	err error,
) {
	return []string{"s1"}, nil
}

type wireBus struct {
	*bus.Bus
	deliver func(ctx context.Context, fact event.Fact) error
}

func (b *wireBus) Subscribe(
	ctx context.Context,
	subscriber string,
	from map[string]int64,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	b.deliver = handler
	return b.Bus.Subscribe(ctx, subscriber, from, handler)
}

func discardWrite(
	context.Context,
	any,
	[]byte,
) error {
	return nil
}

func newWireBus(
	t *testing.T,
) *wireBus {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	held, err := log.New(db, db)
	require.NoError(t, err)
	opened := bus.New(held, held, wireSpaceIDs{}, map[string]port.Source{}, discardWrite, wireClock{})
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	return &wireBus{Bus: opened}
}

type wireSocket struct {
	in     chan wire.Request
	out    chan []byte
	closed chan struct{}
}

func (s *wireSocket) ReadJSON(
	v any,
) error {
	req, ok := v.(*wire.Request)
	if !ok {
		return errWireClosed
	}
	select {
	case *req = <-s.in:
		return nil
	case <-s.closed:
		return errWireClosed
	}
}

func (s *wireSocket) WriteJSON(
	v any,
) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	select {
	case s.out <- raw:
		return nil
	case <-s.closed:
		return errWireClosed
	}
}

func (s *wireSocket) CloseWith(
	int,
	string,
) error {
	close(s.closed)
	return nil
}

const wireDecorationChange = `{"revision":4,
	"changed":%s,
	"removed":[{"owner":"git","space":"s1","target":{"kind":"folder","id":"f-owned"},"surface":"row.subtitle"}]}`

type wireItem struct {
	Kind string `json:"kind"`
	Data any    `json:"data"`
}

type wirePlacement struct {
	surface string
	item    wireItem
}

func wireDecorationPlacements() (
	placed []wirePlacement,
	err error,
) {
	named, path := "git.openReview", "notes.txt"
	params := []witabi.Tuple2[string, string]{{F0: "path", F1: path}}
	segments := []wittypes.Segment{{Text: "main", Tone: wittypes.ToneMuted, Mono: true}}
	subtitle, subtitleErr := decorationwire.FromSubtitle(wittypes.Subtitle{Segments: segments, Priority: 2})
	badge, badgeErr := decorationwire.FromBadge(wittypes.Badge{Text: new("M"), Tone: wittypes.ToneWarning})
	chip, chipErr := decorationwire.FromChip(wittypes.Chip{Icon: new("pr"), Segments: segments, Action: &named})
	notice, noticeErr := decorationwire.FromNotice(wittypes.Notice{Text: "moved", Tone: wittypes.ToneAccent, Action: &named, Params: params})
	actions := decorationwire.FromActionStates([]wittypes.ActionState{{Id: named, Enabled: true, Checked: new(false), Params: params}})
	return []wirePlacement{
		{surface: "row.badges", item: wireItem{Kind: "badge", Data: badge}},
		{surface: "row.subtitle", item: wireItem{Kind: "subtitle", Data: subtitle}},
		{surface: "thread-header.chips", item: wireItem{Kind: "chip", Data: chip}},
		{surface: "thread.notices", item: wireItem{Kind: "notice", Data: notice}},
		{surface: "composer.actions", item: wireItem{Kind: "actions", Data: actions}},
	}, errors.Join(subtitleErr, badgeErr, chipErr, noticeErr)
}

func wireDecorationChanges() (
	changed []byte,
	err error,
) {
	placed, err := wireDecorationPlacements()
	if err != nil {
		return nil, err
	}
	entries := make([]map[string]any, 0, len(placed))
	for _, one := range placed {
		entries = append(entries, map[string]any{
			"key": map[string]any{
				"owner":   "git",
				"space":   "s1",
				"target":  map[string]string{"kind": "thread", "id": "t-ready"},
				"surface": one.surface,
			},
			"items": []wireItem{one.item},
		})
	}
	return json.Marshal(entries)
}

type wireExample struct {
	Name string          `json:"name"`
	Wire json.RawMessage `json:"wire"`
}

type wireGolden struct {
	Frames []wireExample              `json:"frames"`
	Rest   map[string]json.RawMessage `json:"rest"`
}

type wireRig struct {
	t           *testing.T
	bus         *wireBus
	hub         stream.Hub
	frames      []wireExample
	threads     *recordingViewer
	spaces      *recordingViewer
	docs        *recordingDocs
	diagnostics *wireDiagnostics
	done        <-chan struct{}
}

func newWireRig(
	t *testing.T,
) *wireRig {
	t.Helper()
	held := newWireBus(t)
	threads, spaces := &recordingViewer{}, &recordingViewer{}
	docs := &recordingDocs{}
	diagnostics := &wireDiagnostics{}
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
		SpaceFiles:       spaces,
		RowFiles:         &recordingViewer{},
		DocumentAdmitter: fakeAdmitter{},
		DocumentWatcher:  docs,
		Diagnostics:      diagnostics,
		Threads:          wireThreads(),
	})
	require.NoError(t, err)
	deadline, cancel := context.WithTimeout(t.Context(), wireDeadline)
	t.Cleanup(cancel)
	return &wireRig{t: t, bus: held, hub: hub, threads: threads, spaces: spaces, docs: docs, diagnostics: diagnostics, done: deadline.Done()}
}

type wireClient struct {
	rig    *wireRig
	socket *wireSocket
}

func (r *wireRig) connect() *wireClient {
	socket := &wireSocket{in: make(chan wire.Request), out: make(chan []byte), closed: make(chan struct{})}
	ctx, cancel := context.WithCancel(r.t.Context())
	served := make(chan error, 1)
	go func() { served <- transport.Serve(ctx, socket, r.hub) }()
	r.t.Cleanup(func() {
		cancel()
		<-served
	})
	return &wireClient{rig: r, socket: socket}
}

func (c *wireClient) send(
	op string,
	scope string,
) {
	select {
	case c.socket.in <- wire.Request{Op: op, Scope: scope}:
	case <-c.rig.done:
		require.FailNow(c.rig.t, "no reader for the request")
	}
}

func (c *wireClient) next() (
	raw []byte,
) {
	select {
	case raw = <-c.socket.out:
	case <-c.rig.done:
		require.FailNow(c.rig.t, "no frame")
	}
	return raw
}

func (c *wireClient) record(
	names ...string,
) {
	for _, name := range names {
		c.rig.frames = append(c.rig.frames, wireExample{Name: name, Wire: c.next()})
	}
}

func (c *wireClient) ready() {
	var frame wire.Frame
	require.NoError(c.rig.t, json.Unmarshal(c.next(), &frame))
	require.NotEmpty(c.rig.t, frame.Epoch)
	frame.Epoch = wireEpoch
	raw, err := json.Marshal(frame)
	require.NoError(c.rig.t, err)
	c.rig.frames = append(c.rig.frames, wireExample{Name: "ready", Wire: raw})
}

func (r *wireRig) connectionFrames() {
	c := r.connect()
	c.ready()
	c.send("gossip", "")
	c.record("error unknown op")
	c.send(wire.OpSub, "nope:x")
	c.record("closed refused unknown scope")
}

func (r *wireRig) listFrames() {
	c := r.connect()
	c.next()
	c.send(wire.OpSub, "operations")
	c.record("operation thread.create failed", "operation space.delete failed", "operation git running", "operations synced")
	c.send(wire.OpSub, "lsp:t1")
	c.record("lsp signal diagnostics", "lsp synced")
	r.bus.Signal(event.Signal{Name: event.Diagnostics, Target: "/w", Revision: 2})
	c.record("lsp diagnostics delta")
}

func (r *wireRig) rosterFrames() {
	c := r.connect()
	c.next()
	c.send(wire.OpSub, "spaces")
	c.next()
	c.next()
	c.next()
	r.inject(event.Fact{Name: event.SpaceChanged, Target: "s1", Space: "s1", Source: "space", Seq: 30})
	c.record("spaces upsert after subscribe")
	r.inject(event.Fact{Name: event.SpaceDeleted, Target: "s2", Space: "s2", Source: "space", Seq: 31})
	c.record("spaces space gone")
	r.inject(event.Fact{Name: event.ExtensionChanged, Target: "git", Source: "extension", Seq: 32, Payload: []byte(
		`{"id":"git","state":"enabled","version":"1.2.0"}`,
	)})
	c.record("spaces extension.changed")
}

func (r *wireRig) diskFrames() {
	c := r.connect()
	c.next()
	r.threads.refuse(problem.New(problem.WatchLimit, "watch: workspace tree"))
	c.send(wire.OpSub, "files:t1")
	c.record("files closed refused watch limit")
	r.threads.refuse(nil)
	c.send(wire.OpSub, "files:t1")
	c.record("files synced")
	r.bus.Signal(event.Signal{Name: event.FsChanged, Target: "t1", Revision: 6, Payload: []byte(
		`{"type":"renamed","authority":"workspace","path":"a.go","newPath":"b.go","wsId":"t1"}`,
	)})
	c.record("files file_change")
	c.send(wire.OpSub, "doc:/h/notes.md")
	c.record("doc synced")
	r.bus.Signal(event.Signal{Name: event.FsChanged, Target: "/h/notes.md", Revision: 7, Payload: []byte(
		`{"type":"modified","authority":"host","path":"/h/notes.md","wsId":""}`,
	)})
	c.record("doc file_change")
}

func (r *wireRig) chatFrames() {
	c := r.connect()
	c.next()
	c.send(wire.OpSub, "spaces")
	c.record("space with emoji", "space with image", "spaces synced")
	c.send(wire.OpSub, "chat:c1")
	c.record(
		"presence", "chat telemetry", "chat entity", "chat row", "chat synced",
		"chat delta", "chat row from", "chat closed deleted", "presence gone",
	)
	c.send(wire.OpSub, "chat:c2")
	c.next()
	c.record("chat closed resync")
	c.next()
	c.send(wire.OpSub, "chat:c3")
	c.next()
	c.record("chat closed refused gone")
	c.next()
}

func (r *wireRig) spaceFrames() {
	c := r.connect()
	c.next()
	c.send(wire.OpSub, "space:s1")
	c.record(
		"folder user", "folder extension failed with operation", "folder write denied",
		"thread ready", "thread pending with pendingMove", "thread failed with moveFailed", "space synced",
	)
	ctx := r.t.Context()
	require.NoError(r.t, r.bus.Append(ctx, event.Fact{ID: "e1", Name: event.FolderDeleted, Target: "f-user", Space: "s1"}))
	c.record("folder gone")
	require.NoError(r.t, r.bus.Append(ctx, event.Fact{ID: "e2", Name: event.ThreadDeleted, Target: "t-ready", Space: "s1"}))
	c.record("thread gone")
	changed, err := wireDecorationChanges()
	require.NoError(r.t, err)
	change := fmt.Appendf(nil, wireDecorationChange, changed)
	r.bus.Signal(event.Signal{Name: event.DecorationsChanged, Target: "s1", Revision: 4, Payload: change})
	c.record("signal decorations.changed")
	r.bus.Signal(event.Signal{Name: event.SlotChanged, Target: "s1", Revision: 5})
	c.record("signal slot.changed")
	r.inject(event.Fact{Name: event.ThreadPlaced, Target: "t-pending", Space: "s1", Source: "folder", Seq: 20})
	c.record("thread upsert from thread.placed")
	r.inject(event.Fact{Name: "git.review-changed", Target: "git", Source: "extension", Space: "s1", Seq: 21, Payload: []byte(`{"thread":"t-ready"}`)})
	c.record("signal extension.event")
	r.inject(event.Fact{Name: event.Resync, Space: "s1"})
	c.record("space closed resync")
}

func (r *wireRig) inject(
	fact event.Fact,
) {
	require.NoError(r.t, r.bus.deliver(r.t.Context(), fact))
}

func restBody(
	t *testing.T,
	target string,
) json.RawMessage {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	decorationroute.Register(engine.Group("/v1/spaces/:id"), wireDecorations{})
	folderroute.Register(engine.Group("/v1"), folderusecase.Usecase{Reader: wireTree{}}, nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	return rec.Body.Bytes()
}

func declared(
	t *testing.T,
	path string,
	typeName string,
) (
	values []string,
) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	require.NoError(t, err)
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok {
			return true
		}
		if ident, typed := spec.Type.(*ast.Ident); typed && ident.Name == typeName {
			literal, isLiteral := spec.Values[0].(*ast.BasicLit)
			require.True(t, isLiteral)
			value, err := strconv.Unquote(literal.Value)
			require.NoError(t, err)
			values = append(values, value)
		}
		return true
	})
	require.NotEmpty(t, values)
	return values
}

func (r *wireRig) hasReader(
	kind string,
) bool {
	for _, scope := range []string{kind, kind + ":" + probeKey} {
		c := r.connect()
		c.next()
		c.send(wire.OpSub, scope)
		var frame wire.Frame
		require.NoError(r.t, json.Unmarshal(c.next(), &frame))
		if frame.Reason != wire.ReasonRefused {
			return true
		}
	}
	return false
}

func requireEveryKindHasACase(
	r *wireRig,
) {
	entities, scopes := map[string]bool{}, map[string]bool{}
	for _, example := range r.frames {
		var frame wire.Frame
		require.NoError(r.t, json.Unmarshal(example.Wire, &frame))
		if frame.T == wire.FrameEntity {
			entities[frame.Kind] = true
		}
		if frame.Reason != wire.ReasonRefused {
			kind, _, _ := strings.Cut(frame.Scope, ":")
			scopes[kind] = true
		}
	}
	for _, kind := range declared(r.t, "../../domain/event/wire/entity_kind.go", "EntityKind") {
		assert.True(r.t, entities[kind], "entity kind %q has no case", kind)
	}
	for _, kind := range declared(r.t, "internal/subscription/kind.go", "Kind") {
		if r.hasReader(kind) {
			assert.True(r.t, scopes[kind], "scope kind %q has no case", kind)
		}
	}
}

func TestMain(m *testing.M) {
	flag.Bool(updateFlag, false, "rewrite "+wireFile)
	os.Exit(m.Run())
}

func TestWireExamples(t *testing.T) {
	rig := newWireRig(t)
	rig.connectionFrames()
	rig.listFrames()
	rig.chatFrames()
	rig.spaceFrames()
	rig.diskFrames()
	rig.rosterFrames()
	requireEveryKindHasACase(rig)

	got, err := json.MarshalIndent(wireGolden{
		Frames: rig.frames,
		Rest: map[string]json.RawMessage{
			"decorations": restBody(t, "/v1/spaces/s1/decorations"),
			"tree":        restBody(t, "/v1/spaces/s1/tree"),
		},
	}, "", "  ")
	require.NoError(t, err)
	if flag.Lookup(updateFlag).Value.String() == "true" {
		require.NoError(t, os.WriteFile(wireFile, append(got, '\n'), 0o600))
	}
	want, err := os.ReadFile(wireFile)
	require.NoError(t, err)
	assert.JSONEq(t, string(want), string(got))
}
