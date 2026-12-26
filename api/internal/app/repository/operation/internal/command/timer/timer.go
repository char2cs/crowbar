package timer

import (
	"context"
	"errors"
	"sync"
	"time"
)

const expiryInterval = 10 * time.Second

var ErrTimerRunning = errors.New("repository/operation: expiry timer already started")

type Timer struct {
	expirer Expirer
	ticker  Ticker
	report  Reporter

	mu   sync.Mutex
	stop context.CancelFunc
	done chan struct{}
}

func New(
	expirer Expirer,
	ticker Ticker,
	report Reporter,
) *Timer {
	return &Timer{expirer: expirer, ticker: ticker, report: report}
}

func (t *Timer) Start(
	ctx context.Context,
) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.stop != nil {
		return ErrTimerRunning
	}
	runCtx, cancel := context.WithCancel(ctx)
	t.stop = cancel
	t.done = make(chan struct{})
	go t.run(runCtx, t.done)
	return nil
}

func (t *Timer) Stop() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.stop == nil {
		return
	}
	t.stop()
	<-t.done
	t.stop = nil
	t.done = nil
}

func (t *Timer) run(
	ctx context.Context,
	done chan<- struct{},
) {
	defer close(done)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.ticker.After(expiryInterval):
			t.expire(ctx)
		}
	}
}

func (t *Timer) expire(
	ctx context.Context,
) {
	err := t.expirer.Expire(ctx, t.ticker.Now())
	if err != nil && ctx.Err() == nil {
		t.report(err)
	}
}
