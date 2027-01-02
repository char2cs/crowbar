package pending

import (
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

type Status interface {
	Work(dir string) (
		work porcelain.Work,
		err error,
	)
}
