package thread_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/thread"
	"github.com/char2cs/crowbar/api/internal/app/model/feedview"
	"github.com/char2cs/crowbar/api/internal/app/model/telemetryview"
	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
	"github.com/char2cs/crowbar/api/internal/app/model/waitview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/artifact"
	domainfeed "github.com/char2cs/crowbar/api/internal/app/usecase/thread/feed"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeThreadFeeds struct {
	domainfeed.Feed
	frames []feedview.Frame
	err    error
	opened []string
}

func (f *fakeThreadFeeds) Subscribe(
	ctx context.Context,
	id string,
	since int64,
	_ int64,
) (
	frames <-chan feedview.Frame,
	err error,
) {
	f.opened = append(f.opened, fmt.Sprintf("%s since %d bytes %d", id, since, wire.WindowBytes(ctx)))
	if f.err != nil {
		return nil, f.err
	}
	out := make(chan feedview.Frame, len(f.frames))
	for _, fr := range f.frames {
		out <- fr
	}
	close(out)
	return out, nil
}

type fakeThreadArtifacts struct {
	artifact.Artifact
	held map[string]telemetryview.View
}

func (f fakeThreadArtifacts) Telemetry(
	_ context.Context,
	id string,
) (
	telemetry telemetryview.View,
	found bool,
) {
	telemetry, found = f.held[id]
	return telemetry, found
}

func observedTelemetry(
	t *testing.T,
	raw string,
) (
	report telemetryview.View,
) {
	t.Helper()
	require.NoError(t, json.Unmarshal([]byte(raw), &report))
	return report
}

type fakeThreadReads struct {
	read.Read
	held map[string]threadview.View
}

func (f fakeThreadReads) Snapshot(
	_ context.Context,
	id string,
) (
	view threadview.View,
	err error,
) {
	view, found := f.held[id]
	if !found {
		return threadview.View{}, problem.New(problem.NotFound, "no snapshot")
	}
	return view, nil
}

func attachThread(
	t *testing.T,
	feeds *fakeThreadFeeds,
	artifacts fakeThreadArtifacts,
) (
	got []wire.Frame,
	err error,
) {
	t.Helper()
	err = thread.NewSource(feeds, artifacts, fakeThreadReads{}).Attach(t.Context(), "t1", 0, func(f wire.Frame) { got = append(got, f) })
	return got, err
}

func TestSourceThread_AttachMapsEveryFeedFrame(t *testing.T) {
	row := ledgerrow.Row{ChatID: "t1", Seq: 4}
	delta := ledger.Delta{ID: "m1", N: 1, Text: "he"}
	tests := []struct {
		name string
		in   feedview.Frame
		want wire.Frame
	}{
		{"row", feedview.Frame{Type: "row", Row: &row, From: 2}, wire.Frame{T: wire.FrameRow, Row: &row, From: 2}},
		{"delta", feedview.Frame{Type: "delta", Delta: &delta}, wire.Frame{T: wire.FrameDelta, Delta: &delta}},
		{"ready", feedview.Frame{Type: "ready", Seq: 4}, wire.Frame{T: wire.FrameSynced, Seq: 4}},
		{"deleted", feedview.Frame{Type: "deleted"}, wire.Closed("", wire.ReasonDeleted, nil)},
		{"live", feedview.Frame{Type: "live", Live: &threadview.View{ID: "t1", Phase: "live", Version: 7}}, liveEntity(t, threadview.View{ID: "t1", Phase: "live", Version: 7})},
		{"resync", feedview.Frame{Type: "resync", Seq: 3}, wire.Frame{T: wire.FrameClosed, Reason: wire.ReasonResync, Seq: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := attachThread(t, &fakeThreadFeeds{frames: []feedview.Frame{tt.in}}, fakeThreadArtifacts{})

			require.NoError(t, err)
			assert.Equal(t, []wire.Frame{tt.want}, got)
		})
	}
}

func liveEntity(
	t *testing.T,
	view threadview.View,
) wire.Frame {
	t.Helper()
	data, err := json.Marshal(view)
	require.NoError(t, err)
	return wire.Frame{T: wire.FrameEntity, Kind: string(wire.KindChatEntity), ID: view.ID, V: uint64(view.Version), Data: data}
}

func TestSourceThread_AttachEmitsTheLiveStateBeforeTheRows(t *testing.T) {
	view := threadview.View{ID: "t1", Phase: "live", Version: 3, TerminalWait: &waitview.View{Kind: "workspace_trust"}}
	row := ledgerrow.Row{ChatID: "t1", Seq: 1}
	feeds := &fakeThreadFeeds{frames: []feedview.Frame{{Type: "row", Row: &row}}}
	var got []wire.Frame

	err := thread.NewSource(feeds, fakeThreadArtifacts{}, fakeThreadReads{held: map[string]threadview.View{"t1": view}}).
		Attach(t.Context(), "t1", 0, func(f wire.Frame) { got = append(got, f) })

	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, liveEntity(t, view), got[0])
	assert.Equal(t, wire.FrameRow, got[1].T)
}

func TestSourceThread_AttachOpensTheFeedFromTheCursorWithTheWindow(t *testing.T) {
	feeds := &fakeThreadFeeds{}
	ctx := wire.WithWindowBytes(t.Context(), 512)

	err := thread.NewSource(feeds, fakeThreadArtifacts{}, fakeThreadReads{}).Attach(ctx, "t1", 9, func(wire.Frame) {})

	require.NoError(t, err)
	assert.Equal(t, []string{"t1 since 9 bytes 512"}, feeds.opened)
}

func TestSourceThread_AttachEmitsTheTelemetryBeforeTheRows(t *testing.T) {
	row := ledgerrow.Row{ChatID: "t1", Seq: 1}
	feeds := &fakeThreadFeeds{frames: []feedview.Frame{{Type: "row", Row: &row}, {Type: "ready", Seq: 1}}}
	artifacts := fakeThreadArtifacts{held: map[string]telemetryview.View{"t1": observedTelemetry(t, `{
		"source":"probe",
		"context":{"usedTokens":10},
		"rateLimits":[{"id":"5h","label":"Five hours"}],
		"cost":{"totalUsd":1.5},
		"model":{"id":"m","displayName":"Model"}
	}`)}}

	got, err := attachThread(t, feeds, artifacts)

	require.NoError(t, err)
	require.Len(t, got, 3)
	assert.Equal(t, wire.FrameEntity, got[0].T)
	assert.Equal(t, string(wire.KindTelemetry), got[0].Kind)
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
	assert.Equal(t, wire.FrameRow, got[1].T)
	assert.Equal(t, wire.FrameSynced, got[2].T)
}

func TestSourceThread_AttachRefusals(t *testing.T) {
	tests := []struct {
		name string
		feed *fakeThreadFeeds
		code problem.Code
	}{
		{"unknown thread", &fakeThreadFeeds{err: problem.New(problem.NotFound, "nope")}, problem.NotFound},
		{"unreadable feed", &fakeThreadFeeds{err: errors.New("disk")}, problem.Unavailable},
		{"feed fails midway", &fakeThreadFeeds{frames: []feedview.Frame{{Type: "failed"}}}, problem.Unavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := attachThread(t, tt.feed, fakeThreadArtifacts{})

			assert.Equal(t, tt.code, problem.CodeOf(err))
		})
	}
}
