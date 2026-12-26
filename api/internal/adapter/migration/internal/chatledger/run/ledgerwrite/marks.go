package ledgerwrite

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type Marks interface {
	Settled(key string) bool
	Marked(key string) (tally.Counts, bool)
	Mark(key string, n tally.Counts) error
}
