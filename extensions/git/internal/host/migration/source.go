package migration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/record"
)

type Source interface {
	Handoff() (
		entries []record.Entry,
		err error,
	)
}
