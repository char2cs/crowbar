package move

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type Prepares interface {
	PrepareOf(
		move ledger.Move,
	) string
}
