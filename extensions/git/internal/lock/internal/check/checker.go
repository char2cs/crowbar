package check

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
)

type Checker interface {
	Check(
		owner string,
		operation scope.Operation,
	) error
}

type Loader interface {
	Load(owner string) (
		current record.Record,
		err error,
	)
}

type checker struct {
	records Loader
}

func New(records Loader) Checker {
	return checker{records: records}
}
