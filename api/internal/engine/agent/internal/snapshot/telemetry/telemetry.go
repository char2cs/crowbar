package telemetry

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Telemetry interface {
	Set(
		ctx context.Context,
		threadID string,
		report thread.AliasModelTelemetry,
	)
	Get(
		threadID string,
	) (
		thread.AliasModelTelemetry,
		bool,
	)
	Forget(
		ctx context.Context,
		threadID string,
	)
}

type telemetry struct {
	mu      sync.RWMutex
	reports map[string]thread.AliasModelTelemetry
	persist Persistence
}

func NewTelemetry(
	ctx context.Context,
	persist Persistence,
) (
	t Telemetry,
) {
	impl := &telemetry{reports: map[string]thread.AliasModelTelemetry{}, persist: persist}
	rows, err := persist.FindAll(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "snapshot: telemetry hydrate", "err", err)
		return impl
	}
	for _, row := range rows {
		var report thread.AliasModelTelemetry
		if err := json.Unmarshal([]byte(row.ReportJSON), &report); err != nil {
			slog.ErrorContext(ctx, "snapshot: telemetry decode", "thread_id", row.ChatID, "err", err)
			continue
		}
		impl.reports[row.ChatID] = report
	}
	return impl
}

func (t *telemetry) Set(
	ctx context.Context,
	threadID string,
	report thread.AliasModelTelemetry,
) {
	t.mu.Lock()
	t.reports[threadID] = report
	t.mu.Unlock()
	encoded, err := json.Marshal(report)
	if err != nil {
		slog.ErrorContext(ctx, "snapshot: telemetry encode", "thread_id", threadID, "err", err)
		return
	}
	row := agent.ChatTelemetry{ChatID: threadID, ReportJSON: string(encoded), ObservedAt: report.ObservedAt}
	if err := t.persist.Save(ctx, row); err != nil {
		slog.ErrorContext(ctx, "snapshot: telemetry persist", "thread_id", threadID, "err", err)
	}
}

func (t *telemetry) Get(
	threadID string,
) (
	thread.AliasModelTelemetry,
	bool,
) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	report, ok := t.reports[threadID]
	return report, ok
}

func (t *telemetry) Forget(
	ctx context.Context,
	threadID string,
) {
	t.mu.Lock()
	delete(t.reports, threadID)
	t.mu.Unlock()
	if err := t.persist.Delete(ctx, threadID); err != nil {
		slog.ErrorContext(ctx, "snapshot: telemetry forget", "thread_id", threadID, "err", err)
	}
}
