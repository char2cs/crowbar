package threadplan

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type Item struct {
	Key    string
	Counts migrate.Counts
	Write  Write
}
