package ingest

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/commit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/draft"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/held"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/hookdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/ingestrole"
)

type ingest struct {
	deps      Deps
	observing draft.Observing
	retiring  draft.Retiring
	manual    commit.IngestManual
	holding   held.Holding
	releasing held.Releasing
}

func NewIngest(
	deps Deps,
) (
	hookdep.IngestTurns,
	ingestrole.Exiting,
	ingestrole.Watching,
	ingestrole.Committing,
	ingestrole.Probing,
) {
	observing, retiring := draft.NewRowDrafts()
	holding, releasing := held.NewHeld()
	impl := &ingest{
		deps:      deps,
		observing: observing,
		retiring:  retiring,
		manual:    commit.NewIngestManual(),
		holding:   holding,
		releasing: releasing,
	}
	return impl, impl, impl, impl, impl
}

func (r *ingest) ForgetChat(
	chatID string,
) {
	r.retiring.ForgetChat(chatID)
	r.manual.Consume(chatID)
	r.releasing.Release(chatID)
}

func (r *ingest) ArmManualCompaction(
	chatID string,
) {
	r.manual.Arm(chatID)
}
