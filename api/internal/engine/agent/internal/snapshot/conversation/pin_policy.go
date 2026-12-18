package conversation

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type pinPolicy func([]model.LedgerTurn) int
