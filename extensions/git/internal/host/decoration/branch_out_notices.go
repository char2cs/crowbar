package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/alert"
	surface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
)

func NewBranchOutNotices(imports surface.Imports) alert.BranchOutNotices {
	return alert.NewBranchOutNotices(imports)
}

func NewMigrateNotices(imports surface.Imports) alert.MigrateNotices {
	return alert.NewMigrateNotices(imports)
}
