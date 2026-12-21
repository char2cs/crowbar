package draft

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Retiring interface {
	DropRecorded(
		chatID string,
		runnerID string,
		st ledger.State,
	)
	Forget(
		chatID string,
		runnerID string,
		turnID string,
	)
	ForgetChat(
		chatID string,
	)
}
