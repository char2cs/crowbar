package stream_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/artifact"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/feed"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeThreadFeeds struct {
	feed.Feeds
	frames []model.FeedFrameView
	err    error
	opened []string
}

func (f *fakeThreadFeeds) Subscribe(
	ctx context.Context,
	id string,
	since int64,
	_ int64,
) (
	frames <-chan model.FeedFrameView,
	err error,
) {
	f.opened = append(f.opened, fmt.Sprintf("%s since %d bytes %d", id, since, event.WindowBytes(ctx)))
	if f.err != nil {
		return nil, f.err
	}
	out := make(chan model.FeedFrameView, len(f.frames))
	for _, fr := range f.frames {
		out <- fr
	}
	close(out)
	return out, nil
}

type fakeThreadArtifacts struct {
	artifact.Artifacts
	held map[string]model.ThreadTelemetryView
}

func (f fakeThreadArtifacts) Telemetry(
	_ context.Context,
	id string,
) (
	telemetry model.ThreadTelemetryView,
	found bool,
) {
	telemetry, found = f.held[id]
	return telemetry, found
}

func observedTelemetry(
	t *testing.T,
	raw string,
) (
	report model.ThreadTelemetryView,
) {
	t.Helper()
	require.NoError(t, json.Unmarshal([]byte(raw), &report))
	return report
}

type fakeThreadReads struct {
	read.Reads
	held map[string]model.ThreadView
}

func (f fakeThreadReads) Snapshot(
	_ context.Context,
	id string,
) (
	view model.ThreadView,
	err error,
) {
	view, found := f.held[id]
	if !found {
		return model.ThreadView{}, problem.New(problem.NotFound, "no snapshot")
	}
	return view, nil
}

func attachThread(
	t *testing.T,
	feeds *fakeThreadFeeds,
	artifacts fakeThreadArtifacts,
) (
	got []event.Frame,
	err error,
) {
	t.Helper()
	err = stream.NewSourceThread(feeds, artifacts, fakeThreadReads{}).Attach(t.Context(), "t1", 0, func(f event.Frame) { got = append(got, f) })
	return got, err
}

func TestSourceThread_AttachMapsEveryFeedFrame(t *testing.T) {
	row := ledger.Row{ChatID: "t1", Seq: 4}
	delta := ledger.FeedDelta{ID: "m1", N: 1, Text: "he"}
	tests := []struct {
		name string
		in   model.FeedFrameView
		want event.Frame
	}{
		{"row", model.FeedFrameView{Type: "row", Row: &row, From: 2}, event.Frame{T: event.FrameRow, Row: &row, From: 2}},
		{"delta", model.FeedFrameView{Type: "delta", Delta: &delta}, event.Frame{T: event.FrameDelta, Delta: &delta}},
		{"ready", model.FeedFrameView{Type: "ready", Seq: 4}, event.Frame{T: event.FrameSynced, Seq: 4}},
		{"deleted", model.FeedFrameView{Type: "deleted"}, event.Closed("", event.ReasonDeleted, nil)},
		{"live", model.FeedFrameView{Type: "live", Live: &model.ThreadView{ID: "t1", Phase: "live", Version: 7}}, liveEntity(t, model.ThreadView{ID: "t1", Phase: "live", Version: 7})},
		{"resync", model.FeedFrameView{Type: "resync", Seq: 3}, event.Frame{T: event.FrameClosed, Reason: event.ReasonResync, Seq: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := attachThread(t, &fakeThreadFeeds{frames: []model.FeedFrameView{tt.in}}, fakeThreadArtifacts{})

			require.NoError(t, err)
			assert.Equal(t, []event.Frame{tt.want}, got)
		})
	}
}

func liveEntity(
	t *testing.T,
	view model.ThreadView,
) event.Frame {
	t.Helper()
	data, err := json.Marshal(view)
	require.NoError(t, err)
	return event.Frame{T: event.FrameEntity, Kind: string(event.KindChatEntity), ID: view.ID, V: uint64(view.Version), Data: data}
}

func TestSourceThread_AttachEmitsTheLiveStateBeforeTheRows(t *testing.T) {
	view := model.ThreadView{ID: "t1", Phase: "live", Version: 3, TerminalWait: &model.ThreadTerminalWaitView{Kind: "workspace_trust"}}
	row := ledger.Row{ChatID: "t1", Seq: 1}
	feeds := &fakeThreadFeeds{frames: []model.FeedFrameView{{Type: "row", Row: &row}}}
	var got []event.Frame

	err := stream.NewSourceThread(feeds, fakeThreadArtifacts{}, fakeThreadReads{held: map[string]model.ThreadView{"t1": view}}).
		Attach(t.Context(), "t1", 0, func(f event.Frame) { got = append(got, f) })

	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, liveEntity(t, view), got[0])
	assert.Equal(t, event.FrameRow, got[1].T)
}

func TestSourceThread_AttachOpensTheFeedFromTheCursorWithTheWindow(t *testing.T) {
	feeds := &fakeThreadFeeds{}
	ctx := event.WithWindowBytes(t.Context(), 512)

	err := stream.NewSourceThread(feeds, fakeThreadArtifacts{}, fakeThreadReads{}).Attach(ctx, "t1", 9, func(event.Frame) {})

	require.NoError(t, err)
	assert.Equal(t, []string{"t1 since 9 bytes 512"}, feeds.opened)
}

func TestSourceThread_AttachEmitsTheTelemetryBeforeTheRows(t *testing.T) {
	row := ledger.Row{ChatID: "t1", Seq: 1}
	feeds := &fakeThreadFeeds{frames: []model.FeedFrameView{{Type: "row", Row: &row}, {Type: "ready", Seq: 1}}}
	artifacts := fakeThreadArtifacts{held: map[string]model.ThreadTelemetryView{"t1": observedTelemetry(t, `{
		"source":"probe",
		"context":{"usedTokens":10},
		"rateLimits":[{"id":"5h","label":"Five hours"}],
		"cost":{"totalUsd":1.5},
		"model":{"id":"m","displayName":"Model"}
	}`)}}

	got, err := attachThread(t, feeds, artifacts)

	require.NoError(t, err)
	require.Len(t, got, 3)
	assert.Equal(t, event.FrameEntity, got[0].T)
	assert.Equal(t, string(event.KindTelemetry), got[0].Kind)
	assert.Equal(t, "t1", got[0].ID)
	assert.JSONEq(
		t,
		`{
			"observedAt":"0001-01-01T00:00:00Z",
			"source":"probe",
			"context":{"usedTokens":10},
			"rateLimits":[{"id":"5h","label":"Five hours"}],
			"cost":{"totalUsd":1.5},
			"model":{"id":"m","displayName":"Model"}
		}`,
		string(got[0].Data),
	)
	assert.Equal(t, event.FrameRow, got[1].T)
	assert.Equal(t, event.FrameSynced, got[2].T)
}

func TestSourceThread_AttachRefusals(t *testing.T) {
	tests := []struct {
		name string
		feed *fakeThreadFeeds
		code problem.Code
	}{
		{"unknown thread", &fakeThreadFeeds{err: problem.New(problem.NotFound, "nope")}, problem.NotFound},
		{"unreadable feed", &fakeThreadFeeds{err: errors.New("disk")}, problem.Unavailable},
		{"feed fails midway", &fakeThreadFeeds{frames: []model.FeedFrameView{{Type: "failed"}}}, problem.Unavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := attachThread(t, tt.feed, fakeThreadArtifacts{})

			assert.Equal(t, tt.code, problem.CodeOf(err))
		})
	}
}
