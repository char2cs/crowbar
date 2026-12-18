package audit

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/runner"
)

type Auditor struct {
	*runner.Session
}
