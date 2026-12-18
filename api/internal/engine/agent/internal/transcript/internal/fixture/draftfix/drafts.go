package draftfix

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/draft"
)

type Drafts struct {
	draft.Observing
	draft.Retiring
}

func NewDrafts() Drafts {
	observing, retiring := draft.NewRowDrafts()
	return Drafts{Observing: observing, Retiring: retiring}
}
