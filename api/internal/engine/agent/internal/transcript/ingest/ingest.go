package ingest

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/commit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/draft"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/held"
)

type Ingest struct {
	deps    Deps
	drafts  *draft.RowDrafts
	manual  *commit.IngestManual
	unbound *held.Held
}

func NewIngest(
	deps Deps,
) *Ingest {
	return &Ingest{
		deps:    deps,
		drafts:  draft.NewRowDrafts(),
		manual:  &commit.IngestManual{Chats: map[string]bool{}},
		unbound: held.NewHeld(),
	}
}

func (r *Ingest) ForgetChat(
	chatID string,
) {
	r.drafts.ForgetChat(chatID)
	r.manual.Consume(chatID)
	r.unbound.Release(chatID)
}

func (r *Ingest) ArmManualCompaction(
	chatID string,
) {
	r.manual.Arm(chatID)
}
