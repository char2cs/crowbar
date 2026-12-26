package stream

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	windowport "github.com/char2cs/crowbar/api/internal/engine/agent/port/window"
)

func NewFeedLedger(
	ledger ledgerport.Ledger,
	reader ledgerport.Reader,
	window windowport.Trimmer,
) frame.FeedLedger {
	return feedLedger{ledger: ledger, reader: reader, window: window}
}

func NewFeedDrafts(
	watching *late.Late[intake.Watching],
) feed.Drafts {
	return feedDrafts{watching: watching}
}
