package displace

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type displacing struct {
	live   table.Table[runlive.RunnerExit]
	settle func(ctx context.Context, threadID string) (st ledger.State, err error)
	ender  SwitchEnder
}

func NewSwitchDisplace(
	live table.Table[runlive.RunnerExit],
	settle func(ctx context.Context, threadID string) (st ledger.State, err error),
	ender SwitchEnder,
) SwitchDisplace {
	return &displacing{live: live, settle: settle, ender: ender}
}

func (d *displacing) Displace(
	ctx context.Context,
	hold lease.Hold,
	threadID string,
) (
	retry bool,
	err error,
) {
	if _, live := d.live.ByThread(threadID); !live {
		return false, nil
	}
	if retry, err = d.endIdle(ctx, threadID); retry || err != nil {
		return retry, err
	}
	err = hold.Outside(ctx, func() error { return d.ender.QuitOutgoingCLI(ctx, threadID) })
	return err == nil, err
}

func (d *displacing) endIdle(
	ctx context.Context,
	threadID string,
) (
	retry bool,
	err error,
) {
	d.live.InTurnOrder(threadID, func() {
		retry, err = d.busy(ctx, threadID)
		if !retry && err == nil {
			d.ender.MarkOutgoingEnding(threadID)
		}
	})
	return retry, err
}

func (d *displacing) busy(
	ctx context.Context,
	threadID string,
) (
	pending bool,
	err error,
) {
	st, err := d.settle(ctx, threadID)
	if err != nil {
		return false, fmt.Errorf("lifecycle: switch provider: %w", err)
	}
	if len(st.PendingPrompts()) > 0 {
		return true, nil
	}
	if st.Busy() {
		return false, record.ErrBusy
	}
	return false, nil
}
