package migration

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type dropItem struct {
	key    string
	counts migrate.Counts
	op     *operation.Operation
}
