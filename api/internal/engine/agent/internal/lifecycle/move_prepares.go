package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type MovePrepares interface {
	PrepareOf(
		move ledger.Move,
	) string
}
