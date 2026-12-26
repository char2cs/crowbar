package thread

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
)

type Item struct {
	Key    string
	Counts tally.Counts
	Write  intake.ThreadWrite
}
