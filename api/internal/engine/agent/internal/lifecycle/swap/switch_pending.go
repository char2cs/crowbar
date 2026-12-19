package swap

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SwitchPending interface {
	WaitOut(
		ctx context.Context,
		hold *thread.LiveHold,
		threadID string,
	) (
		waited bool,
		err error,
	)
}

type switchPending struct {
	orphans SwitchOrphans
	reader  port.LedgerReader
}

func NewSwitchPending(
	orphans SwitchOrphans,
	reader port.LedgerReader,
) SwitchPending {
	return &switchPending{orphans: orphans, reader: reader}
}

func (p *switchPending) WaitOut(
	ctx context.Context,
	hold *thread.LiveHold,
	threadID string,
) (
	waited bool,
	err error,
) {
	st, err := p.orphans.Settle(ctx, threadID)
	if err != nil {
		return false, fmt.Errorf("lifecycle: switch provider: %w", err)
	}
	if len(st.PendingPrompts()) == 0 {
		return false, nil
	}
	return true, hold.Outside(ctx, func() error { return p.awaitNone(ctx, threadID) })
}

func (p *switchPending) awaitNone(
	park context.Context,
	threadID string,
) error {
	logged := false
	for {
		if _, err := p.orphans.Settle(park, threadID); err != nil {
			return fmt.Errorf("lifecycle: switch provider: %w", err)
		}
		st, changed, err := p.reader.Watch(park, threadID)
		if err != nil {
			return fmt.Errorf("lifecycle: switch provider: watch ledger: %w", err)
		}
		if len(st.PendingPrompts()) == 0 {
			return nil
		}
		if !logged {
			slog.InfoContext(park, "lifecycle: switch provider: waiting for the pending prompt", "thread_id", threadID)
			logged = true
		}
		select {
		case <-changed:
		case <-park.Done():
			return fmt.Errorf("lifecycle: switch provider: waiting for the pending prompt: %w", park.Err())
		}
	}
}
