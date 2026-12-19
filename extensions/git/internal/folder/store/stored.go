package store

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
)

type Stored struct {
	ID       string
	Rev      uint64
	Detached bool
	Spec     record.Spec
}
