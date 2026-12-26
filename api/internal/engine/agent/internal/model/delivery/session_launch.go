package delivery

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type SessionLaunch struct {
	ResumeID  string
	Assign    *ledger.Row
	AfterLoss bool
	RelayID   string
}
