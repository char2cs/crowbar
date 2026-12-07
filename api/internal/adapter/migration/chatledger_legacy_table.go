package migration

import (
	"database/sql"
)

type chatledgerLegacyTable struct {
	db, name string
	cols     []chatledgerLegacyCol
	order    string
	scan     func(*chatledgerReader, *sql.Rows) error
}
