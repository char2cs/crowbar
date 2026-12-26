package watch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store/runstate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
)

func NewTerminalWaits(
	watcher termwait.Watcher,
) runstate.Waits {
	return terminalWaits{termwait: watcher}
}

func NewNoticeFailer(
	locks exclusion.Locks,
	ingest intake.Watching,
) interface {
	FailTurn(ctx context.Context, runner model.Runner, notice provider.TerminalNotice)
} {
	return noticeFailer{locks: locks, ingest: ingest}
}
