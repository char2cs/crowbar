package transcript

import "github.com/char2cs/crowbar/api/internal/domain"

type turnShown struct {
	order, seq int64
	turn       domain.LedgerTurn
}
