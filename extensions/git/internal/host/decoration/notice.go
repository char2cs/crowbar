package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/alert"
)

type (
	BranchOutNotices = alert.BranchOutNotices
	MigrateNotices   = alert.MigrateNotices
)

func NewBranchOutNotices(imports Imports) BranchOutNotices {
	return alert.NewBranchOutNotices(imports)
}

func NewMigrateNotices(imports Imports) MigrateNotices {
	return alert.NewMigrateNotices(imports)
}
