package stream

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/artifact"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/feed"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	threadFeedReady   = "ready"
	threadFeedDeleted = "deleted"
	threadFeedFailed  = "failed"
)

var (
	errThreadFeedFailed = errors.New("its feed failed")
	errThreadGone       = problem.New(problem.NotFound, "That chat no longer exists")
	errThreadUnreadable = problem.New(problem.Unavailable, "This chat's history could not be read")
)

type SourceThread struct {
	feeds     feed.Feeds
	artifacts artifact.Artifacts
	reads     read.Reads
}

func NewSourceThread(
	feeds feed.Feeds,
	artifacts artifact.Artifacts,
	reads read.Reads,
) *SourceThread {
	return &SourceThread{feeds: feeds, artifacts: artifacts, reads: reads}
}

func (s *SourceThread) Attach(
	ctx context.Context,
	id string,
	since int64,
	emit func(f event.Frame),
) (
	err error,
) {
	frames, err := s.feeds.Subscribe(ctx, id, since, event.WindowBytes(ctx))
	if problem.CodeOf(err) == problem.NotFound {
		slog.DebugContext(ctx, "stream: thread refused", "thread_id", id, "err", err)
		return errThreadGone
	}
	if err != nil {
		return unreadableThread(ctx, id, err)
	}
	s.emitTelemetry(ctx, id, emit)
	s.emitLive(ctx, id, emit)
	for f := range frames {
		switch {
		case f.Type == threadFeedFailed:
			return unreadableThread(ctx, id, errThreadFeedFailed)
		case f.Live != nil:
			emitLiveEntity(ctx, *f.Live, emit)
		case f.Row != nil:
			emit(event.Frame{T: event.FrameRow, Row: f.Row, From: f.From})
		case f.Delta != nil:
			emit(event.Frame{T: event.FrameDelta, Delta: f.Delta})
		case f.Type == threadFeedReady:
			emit(event.Frame{T: event.FrameSynced, Seq: f.Seq})
		case f.Type == threadFeedDeleted:
			emit(event.Closed("", event.ReasonDeleted, nil))
		default:
			emit(event.Frame{T: event.FrameClosed, Reason: event.ReasonResync, Seq: f.Seq})
		}
	}
	return nil
}

func (s *SourceThread) emitTelemetry(
	ctx context.Context,
	id string,
	emit func(f event.Frame),
) {
	view, found := s.artifacts.Telemetry(ctx, id)
	if !found {
		return
	}
	data, err := json.Marshal(view)
	if err != nil {
		slog.ErrorContext(ctx, "stream: encode a thread's telemetry", "thread_id", id, "err", err)
		return
	}
	emit(event.Frame{T: event.FrameEntity, Kind: string(event.KindTelemetry), ID: id, Data: data})
}

func (s *SourceThread) emitLive(
	ctx context.Context,
	id string,
	emit func(f event.Frame),
) {
	view, err := s.reads.Snapshot(ctx, id)
	if err != nil {
		slog.WarnContext(ctx, "stream: read a thread's live state", "thread_id", id, "err", err)
		return
	}
	emitLiveEntity(ctx, view, emit)
}

func emitLiveEntity(
	ctx context.Context,
	view model.ThreadView,
	emit func(f event.Frame),
) {
	data, err := json.Marshal(view)
	if err != nil {
		slog.ErrorContext(ctx, "stream: encode a thread's live state", "thread_id", view.ID, "err", err)
		return
	}
	emit(event.Frame{T: event.FrameEntity, Kind: string(event.KindChatEntity), ID: view.ID, V: uint64(max(view.Version, 0)), Data: data})
}

func unreadableThread(
	ctx context.Context,
	id string,
	cause error,
) (
	err error,
) {
	slog.WarnContext(ctx, "stream: thread unreadable", "thread_id", id, "err", cause)
	return errThreadUnreadable
}
