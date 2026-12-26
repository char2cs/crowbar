package ledger

import (
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

const fileName = "ledger.jsonl"

func Path(
	h home.Home,
) string {
	return filepath.Join(h.MigrateDir(), fileName)
}
