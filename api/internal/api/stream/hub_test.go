package stream_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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
		FileRoots:        fakeRoots{refused: "gone"},
		DocumentAdmitter: fakeAdmitter{},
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
		{"lsp has nothing held", "lsp:/w", []string{wire.FrameSynced}, []string{"lsp:/w"}, ""},
		{"files gate refuses a key with no root", "files:gone", []string{wire.FrameClosed}, []string{"files:gone"}, problem.NotFound},
		{"files gate admits a key with a root", "files:kept", []string{wire.FrameClosed}, []string{"files:kept"}, problem.InvalidArgument},
		{"doc gate refuses another document", "doc:/h/other.md", []string{wire.FrameClosed}, []string{"doc:/h/other.md"}, problem.Forbidden},
		{"a gated scope without a source is refused", "doc:/h/notes.md", []string{wire.FrameClosed}, []string{"doc:/h/notes.md"}, problem.InvalidArgument},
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
