package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/alert"
)

type (
	BranchOutNotices = alert.BranchOutNotices
)

func NewBranchOutNotices(imports Imports) BranchOutNotices {
	return alert.NewBranchOutNotices(imports)
}
