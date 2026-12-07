package migration

import (
	"database/sql"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type chatledgerSource struct {
	h       home.Home
	dbs     map[string]*sql.DB
	tables  []chatledgerLegacyTable
	sel     map[string]string
	byKey   map[string]bool
	runners map[string][]ChatledgerLegacyRunner
	written time.Time
}
