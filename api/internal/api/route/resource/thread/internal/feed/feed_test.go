package feed_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/feed"
	"github.com/char2cs/crowbar/api/internal/app/model/feedview"
	"github.com/char2cs/crowbar/api/internal/app/model/telemetryview"
	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

const (
	surfaceTerminal = "terminal"
	surfaceChat     = "chat"
	spaceID         = "space-1"
	threadID        = "4f1c2c0e-6b1f-4a8e-9d5f-0c1f7a1b2c3d"
)

type fakeThreads struct {
	created   map[string]threadview.View
	records   map[string]threadview.View
	snapshots map[string]threadview.View
	err       error
}

func newFake() *fakeThreads {
	view := threadview.View{ID: threadID, Space: spaceID, Title: "Fix"}
	return &fakeThreads{
		created:   map[string]threadview.View{},
		records:   map[string]threadview.View{threadID: view},
		snapshots: map[string]threadview.View{threadID: view},
	}
}

func (f *fakeThreads) Get(
	_ context.Context,
	id string,
) (
	view threadview.View,
	err error,
) {
	if f.err != nil {
		return threadview.View{}, f.err
	}
	return f.records[id], nil
}

func (f *fakeThreads) List(
	_ context.Context,
	_ string,
) (
	views []threadview.View,
	err error,
) {
	if f.err != nil {
		return nil, f.err
	}
	for _, record := range f.records {
		views = append(views, record)
	}
	return views, nil
}

func (f *fakeThreads) Snapshot(
	_ context.Context,
	id string,
) (
	snapshot threadview.View,
	err error,
) {
	if f.err != nil {
		return threadview.View{}, f.err
	}
	return f.snapshots[id], nil
}

func serve(
	t *testing.T,
	engine *gin.Engine,
	path string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/spaces/"+spaceID+"/threads"+path, nil)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

type fakeFeeds struct {
	page  feedview.RowsPage
	row   ledgerrow.Row
	asked [2]int64
	seq   int64
	err   error
}

func (f *fakeFeeds) Subscribe(
	_ context.Context,
	_ string,
	_ int64,
	_ int64,
) (
	frames <-chan feedview.Frame,
	err error,
) {
	return nil, f.err
}

func (f *fakeFeeds) Rows(
	_ context.Context,
	_ string,
	before int64,
	bytes int64,
) (
	page feedview.RowsPage,
	err error,
) {
	f.asked = [2]int64{before, bytes}
	return f.page, f.err
}

func (f *fakeFeeds) Row(
	_ context.Context,
	_ string,
	seq int64,
) (
	row ledgerrow.Row,
	err error,
) {
	f.seq = seq
	return f.row, f.err
}

type fakeArtifacts struct {
	report  telemetryview.View
	found   bool
	handoff string
	blob    []byte
	err     error
}

func (f *fakeArtifacts) Telemetry(
	_ context.Context,
	_ string,
) (
	telemetry telemetryview.View,
	found bool,
) {
	return f.report, f.found
}

func (f *fakeArtifacts) Handoff(
	_ context.Context,
	_ string,
) (
	handoff string,
	err error,
) {
	return f.handoff, f.err
}

func (f *fakeArtifacts) Blob(
	_ context.Context,
	_ string,
	_ string,
) (
	data []byte,
	err error,
) {
	return f.blob, f.err
}

func feedEngine(
	t *testing.T,
	feeds *fakeFeeds,
	artifacts *fakeArtifacts,
) *gin.Engine {
	t.Helper()
	return mount(t, usecase.Usecase{Reads: newFake(), Feeds: feeds, Artifacts: artifacts})
}

func mount(
	t *testing.T,
	threads usecase.Usecase,
) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	feed.Register(engine.Group("/v1"), threads, nil)
	return engine
}

func TestRegisterMountsFeedRoutes(t *testing.T) {
	item := "/" + threadID
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{"rows", item + "/rows", http.StatusOK},
		{"row", item + "/rows/4", http.StatusOK},
		{"blob", item + "/blobs/ref-1", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := feedEngine(t, &fakeFeeds{}, &fakeArtifacts{})

			rec := serve(t, engine, tt.path)

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
		})
	}
}

func TestFeedRoutesRefuseThreadOfAnotherSpace(t *testing.T) {
	item := "/" + threadID
	tests := []struct {
		name string
		path string
	}{
		{"rows", item + "/rows"},
		{"row", item + "/rows/4"},
		{"blob", item + "/blobs/ref-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reads := newFake()
			reads.records[threadID] = threadview.View{ID: threadID, Space: "other"}
			engine := mount(t, usecase.Usecase{
				Reads:     reads,
				Feeds:     &fakeFeeds{},
				Artifacts: &fakeArtifacts{found: true, handoff: "secret"},
			})

			rec := serve(t, engine, tt.path)

			require.Equal(t, http.StatusNotFound, rec.Code)
			require.NotContains(t, rec.Body.String(), "secret")
		})
	}
}
