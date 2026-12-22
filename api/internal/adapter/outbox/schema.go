package outbox

import "gorm.io/gorm"

type schema struct {
	db *gorm.DB
}

const (
	Table = "outbox"

	Schema = `CREATE TABLE IF NOT EXISTS outbox (
		seq INTEGER PRIMARY KEY AUTOINCREMENT,
		fact BLOB NOT NULL,
		created INTEGER NOT NULL DEFAULT (unixepoch())
	)`
)
