package plan

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type Recorded struct {
	Marked func(key string) (migrate.Counts, bool)
	Noted  func(key string) (migrate.Note, bool)
}
