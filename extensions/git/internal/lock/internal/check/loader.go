package check

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/record"
)

type Loader interface {
	Load(owner string) (
		current record.Record,
		err error,
	)
}
