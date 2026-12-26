package transcript

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/commit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter/ledgerlock"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/draft"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/holdback"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
)

type ingester struct {
	deps      Deps
	observing draft.Observing
	retiring  draft.Retiring
	manual    commit.IngestManual
	holding   holdback.Holding
	releasing holdback.Releasing
}

func NewIngest(
	deps Deps,
) (
	turns ledgerlock.IngestTurns,
	exiting intake.Exiting,
	watching intake.Watching,
	committing intake.Committing,
) {
	observing, retiring := draft.NewRowDrafts()
	holding, releasing := holdback.NewHeld()
	impl := &ingester{
		deps:      deps,
		observing: observing,
		retiring:  retiring,
		manual:    commit.NewIngestManual(),
		holding:   holding,
		releasing: releasing,
	}
	return impl, impl, impl, impl
}

func (r *ingester) ForgetChat(
	chatID string,
) {
	r.retiring.ForgetChat(chatID)
	r.manual.Consume(chatID)
	r.releasing.Release(chatID)
}

func (r *ingester) ArmManualCompaction(
	chatID string,
) {
	r.manual.Arm(chatID)
}
