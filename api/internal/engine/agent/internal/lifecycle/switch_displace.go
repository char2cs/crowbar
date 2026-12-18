package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
)

type SwitchDisplace struct {
	live    *RunnerLive
	orphans *SwitchOrphans
	ender   SwitchEnder
}

func NewSwitchDisplace(
	live *RunnerLive,
	orphans *SwitchOrphans,
	ender SwitchEnder,
) *SwitchDisplace {
	return &SwitchDisplace{live: live, orphans: orphans, ender: ender}
}

func (d *SwitchDisplace) Displace(
	ctx context.Context,
	hold *threadhold.Hold,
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

func (d *SwitchDisplace) endIdle(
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

func (d *SwitchDisplace) busy(
	ctx context.Context,
	threadID string,
) (
	pending bool,
	err error,
) {
	st, err := d.orphans.Settle(ctx, threadID)
	if err != nil {
		return false, fmt.Errorf("lifecycle: switch provider: %w", err)
	}
	if len(st.PendingPrompts()) > 0 {
		return true, nil
	}
	if st.Busy() {
		return false, fault.ErrBusy
	}
	return false, nil
}
