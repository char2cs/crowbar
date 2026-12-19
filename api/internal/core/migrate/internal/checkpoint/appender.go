package checkpoint

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
)

type Appender interface {
	Append(r ledger.Record) error
	Records() []ledger.Record
}
