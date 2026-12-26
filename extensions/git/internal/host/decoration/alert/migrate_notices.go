package alert

import (
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
)

type MigrateNotices interface {
	Set(thread string, value report.Notice) error
}
