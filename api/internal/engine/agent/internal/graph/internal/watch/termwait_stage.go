package watch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait/source"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

func NewTermwait(
	runners source.Runners,
	ledger ledgerport.Ledger,
	screens source.Screens,
	providers func(
		ctx context.Context,
		providerID string,
	) (
		*descriptor.Descriptor,
		error,
	),
	publish func(
		threadID string,
		wait terminal.Wait,
	),
	locks exclusion.Locks,
	ingest intake.Watching,
) termwait.Watcher {
	return termwait.NewWatcher(termwait.Deps{
		Runners:   runners,
		Ledger:    ledger,
		Screens:   screens,
		Providers: screen.NewProviderScreens(providers),
		Publish:   publish,
		OnNotice:  noticeFailer{locks: locks, ingest: ingest}.FailTurn,
	})
}
