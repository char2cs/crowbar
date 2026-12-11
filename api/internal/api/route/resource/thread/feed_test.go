package thread_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type fakeFeeds struct {
	page  model.FeedRowsPageView
	row   ledger.Row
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
	frames <-chan model.FeedFrameView,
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
	page model.FeedRowsPageView,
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
	row ledger.Row,
	err error,
) {
	f.seq = seq
	return f.row, f.err
}

type fakeArtifacts struct {
	report  model.ThreadTelemetryView
	found   bool
	handoff string
	blob    []byte
	err     error
}

func (f *fakeArtifacts) Telemetry(
	_ context.Context,
	_ string,
) (
	telemetry model.ThreadTelemetryView,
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

type fakeSlash struct {
	catalog agent.SlashCatalog
	asked   string
	err     error
}

func (f *fakeSlash) SlashCatalog(
	_ context.Context,
	threadID string,
) (
	catalog agent.SlashCatalog,
	err error,
) {
	f.asked = threadID
	return f.catalog, f.err
}

func feedEngine(
	t *testing.T,
	feeds *fakeFeeds,
	artifacts *fakeArtifacts,
	slash *fakeSlash,
) *gin.Engine {
	t.Helper()
	return mount(t, usecase.Usecase{Reads: newFake(), Feeds: feeds, Artifacts: artifacts}, slash)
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
		{"telemetry", item + "/telemetry", http.StatusNoContent},
		{"handoff", item + "/handoff", http.StatusOK},
		{"slash catalog", item + "/slash-catalog", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := feedEngine(t, &fakeFeeds{}, &fakeArtifacts{}, &fakeSlash{})

			rec := serve(t, engine, http.MethodGet, tt.path, "")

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
		{"telemetry", item + "/telemetry"},
		{"handoff", item + "/handoff"},
		{"slash catalog", item + "/slash-catalog"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reads := newFake()
			reads.records[threadID] = model.ThreadView{ID: threadID, Space: "other"}
			slash := &fakeSlash{}
			engine := mount(t, usecase.Usecase{
				Reads:     reads,
				Feeds:     &fakeFeeds{},
				Artifacts: &fakeArtifacts{found: true, handoff: "secret"},
			}, slash)

			rec := serve(t, engine, http.MethodGet, tt.path, "")

			require.Equal(t, http.StatusNotFound, rec.Code)
			require.NotContains(t, rec.Body.String(), "secret")
			require.Empty(t, slash.asked)
		})
	}
}
