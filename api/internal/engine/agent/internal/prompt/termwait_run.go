package prompt

import (
	"context"
	"log/slog"
	"time"
)

func (w *Termwait) Run(
	ctx context.Context,
) {
	go func() {
		defer recoverTermwait(ctx)
		w.loop(ctx)
	}()
}

func recoverTermwait(
	ctx context.Context,
) {
	if recovered := recover(); recovered != nil {
		slog.ErrorContext(ctx, "agent: termwait: recovered panic", "panic", recovered)
	}
}

func (w *Termwait) Wake() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *Termwait) loop(
	ctx context.Context,
) {
	ticker := time.NewTicker(w.interval())
	defer ticker.Stop()
	for w.cycle(ctx, ticker) {
	}
}

func (w *Termwait) cycle(
	ctx context.Context,
	ticker *time.Ticker,
) bool {
	if w.sweep(ctx) {
		return awaitTick(ctx, ticker)
	}
	return w.awaitWake(ctx, ticker)
}

func awaitTick(
	ctx context.Context,
	ticker *time.Ticker,
) bool {
	select {
	case <-ctx.Done():
		return false
	case <-ticker.C:
		return true
	}
}

func (w *Termwait) awaitWake(
	ctx context.Context,
	ticker *time.Ticker,
) bool {
	ticker.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-w.wake:
		ticker.Reset(w.interval())
		return true
	}
}
