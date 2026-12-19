package audit

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/runner"
)

type Auditor struct {
	*runner.Session
}
