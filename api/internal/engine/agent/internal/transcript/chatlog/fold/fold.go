package fold

import (
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Fold interface {
	Apply(
		row modelledger.Row,
	)
	Said() []chat.LedgerTurn
}

func New() Fold {
	return &turnFold{Turns: map[string]*turnFact{}, runners: map[string]string{}}
}
