package thread

import (
	_ "example.com/api/internal/engine/git"
)

type Thread struct {
	Branch string
	name   string
}

func Rebase() {}

func Use(record Thread) string {
	return record.Branch + "branch" + record.name
}
