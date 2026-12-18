package swap

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swapdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type SwitchDisplace struct {
	Live    *live.RunnerLive
	orphans *SwitchOrphans
	ender   swapdep.SwitchEnder
}

func NewSwitchDisplace(
	live *live.RunnerLive,
	orphans *SwitchOrphans,
	ender swapdep.SwitchEnder,
) *SwitchDisplace {
	return &SwitchDisplace{Live: live, orphans: orphans, ender: ender}
}

func (d *SwitchDisplace) Displace(
	ctx context.Context,
	hold *thread.LiveHold,
	threadID string,
) (
	retry bool,
	err error,
) {
	if _, live := d.Live.ByThread(threadID); !live {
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
	d.Live.InTurnOrder(threadID, func() {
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
		return false, thread.ErrBusy
	}
	return false, nil
}
