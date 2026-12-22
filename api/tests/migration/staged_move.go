package migration

import (
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

type stagedMove struct {
	ledgermove.Move
	BranchOut bool `json:"branchOut"`
}
