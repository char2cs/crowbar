package alert

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
)

type MigrateNotices interface {
	Set(thread string, value report.Notice) error
}

func NewMigrateNotices(imports surface.Imports) MigrateNotices {
	return importedMigrateNotices{store: surface.Client{Imports: imports}}
}
