package audit

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Auditor interface {
	WorkAtRisk(req RiskRequest) (
		risk Risk,
		err error,
	)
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
}

type auditor struct {
	session Session
}

func New(session Session) Auditor {
	return auditor{session: session}
}
