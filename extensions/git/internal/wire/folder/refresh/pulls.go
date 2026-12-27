package refresh

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
)

type Pulls interface {
	Load(folder string) (
		record pr.Record,
		found bool,
		err error,
	)
}
