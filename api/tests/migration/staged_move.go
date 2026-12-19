package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type stagedMove struct {
	ledger.Move
	BranchOut bool `json:"branchOut"`
}
