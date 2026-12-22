package dropplan

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Item struct {
	Key    string
	Counts tally.Counts
	Op     *operation.Operation
}
