package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/alert"
)

type MigrateNotices = alert.MigrateNotices

func NewMigrateNotices(imports Imports) MigrateNotices {
	return alert.NewMigrateNotices(imports)
}
