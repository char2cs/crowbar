package store

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
)

type Upserts interface {
	Upsert(
		space string,
		spec record.Spec,
		rev uint64,
	) (
		stored Stored,
		err error,
	)
}
