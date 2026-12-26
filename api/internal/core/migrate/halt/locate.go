package halt

import (
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/backup"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
)

func Locate(
	h home.Home,
	known int,
	layout int,
	v outcome.View,
	reason Reason,
	message string,
) (
	halt *Halt,
) {
	halt = &Halt{Reason: reason, Message: message, Layout: layout, Known: known}
	if _, err := os.Stat(ledger.Path(h)); err == nil {
		halt.Ledger = ledger.Path(h)
	}
	if path := v.BackupInForce().Path; backup.OnDisk(path) {
		halt.Backup = path
		halt.Message = fmt.Sprintf("%s (your data from before this migration is backed up in %s)", message, path)
	}
	return halt
}
