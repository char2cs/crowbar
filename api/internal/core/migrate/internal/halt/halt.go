package halt

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ident"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

type Halt struct {
	Reason  Reason    `json:"reason"`
	Message string    `json:"message"`
	Step    *ident.ID `json:"step,omitempty"`
	Phase   string    `json:"phase,omitempty"`
	Layout  int       `json:"layout"`
	Known   int       `json:"known"`
	Run     string    `json:"run,omitempty"`
	Ledger  string    `json:"ledger,omitempty"`
	Backup  string    `json:"backup,omitempty"`
}

func (h *Halt) Error() string {
	return h.Message
}

func (h *Halt) At(
	s step.Step,
) *Halt {
	id := s.ID()
	h.Step, h.Phase = &id, s.Phase.String()
	return h
}
