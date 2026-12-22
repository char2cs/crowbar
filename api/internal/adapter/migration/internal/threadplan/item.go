package threadplan

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type Item struct {
	Key    string
	Counts tally.Counts
	Write  Write
}
