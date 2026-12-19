package settle

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Leaver interface {
	Stoppable(
		dir string,
		op string,
		args ...string,
	) error
}

type Session interface {
	Run(
		dir string,
		args ...string,
	) (
		result cli.Result,
		err error,
	)
	Exists(path string) bool
	GitDir(dir string) string
	Abort(dir string) error
}

type leaver struct {
	session Session
}

func New(session Session) Leaver {
	return leaver{session: session}
}
