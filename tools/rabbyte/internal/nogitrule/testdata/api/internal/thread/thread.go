package thread

import (
	_ "example.com/api/internal/engine/git"
)

type Record struct {
	Branch string
	name   string
}

func Rebase() {}

func Use(record Record) string {
	return record.Branch + "branch" + record.name
}
