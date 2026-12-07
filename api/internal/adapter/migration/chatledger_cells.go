package migration

import (
	"database/sql"
)

type chatledgerCells struct {
	vals []sql.NullString
	next int
	err  error
}
