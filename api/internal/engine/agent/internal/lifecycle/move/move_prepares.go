package move

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

type Prepares interface {
	PrepareOf(
		move runner.Move,
	) string
}
