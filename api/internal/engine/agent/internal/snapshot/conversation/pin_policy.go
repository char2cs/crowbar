package conversation

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type pinPolicy func([]ledger.Turn) int
