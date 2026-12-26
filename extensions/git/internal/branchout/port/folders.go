package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/record"
)

type Folders interface {
	List(space string) (
		specs []record.Spec,
		err error,
	)
	Upsert(
		space string,
		spec record.Spec,
	) error
	Relabel(
		space string,
		key string,
		label string,
	) error
	Remove(
		space string,
		key string,
	) error
}
