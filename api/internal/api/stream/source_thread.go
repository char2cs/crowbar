package stream

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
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
	feeds     thread.Feeds
	artifacts thread.Artifacts
}

func NewSourceThread(
	feeds thread.Feeds,
	artifacts thread.Artifacts,
) *SourceThread {
	return &SourceThread{feeds: feeds, artifacts: artifacts}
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
	for f := range frames {
		switch {
		case f.Type == threadFeedFailed:
			return unreadableThread(ctx, id, errThreadFeedFailed)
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
	report, found := s.artifacts.Telemetry(id)
	if !found {
		return
	}
	view := model.ThreadTelemetryView{ObservedAt: report.ObservedAt, Source: report.Source}
	if c := report.Context; c != nil {
		view.Context = &model.ThreadContextUsageView{
			CapacityTokens:   c.CapacityTokens,
			UsedTokens:       c.UsedTokens,
			UsedPercent:      c.UsedPercent,
			RemainingPercent: c.RemainingPercent,
		}
	}
	for _, w := range report.RateLimits {
		view.RateLimits = append(view.RateLimits, model.ThreadRateLimitView{
			ID:          w.ID,
			Label:       w.Label,
			UsedPercent: w.UsedPercent,
			ResetsAt:    w.ResetsAt,
		})
	}
	if c := report.Cost; c != nil {
		view.Cost = &model.ThreadSessionCostView{TotalUSD: c.TotalUSD, APIDurationMS: c.APIDurationMS}
	}
	if m := report.Model; m != nil {
		view.Model = &model.ThreadModelIdentityView{ID: m.ID, DisplayName: m.DisplayName}
	}
	data, err := json.Marshal(view)
	if err != nil {
		slog.ErrorContext(ctx, "stream: encode a thread's telemetry", "thread_id", id, "err", err)
		return
	}
	emit(event.Frame{T: event.FrameEntity, Kind: string(event.KindTelemetry), ID: id, Data: data})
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
