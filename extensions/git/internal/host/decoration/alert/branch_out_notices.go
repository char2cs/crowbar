package alert

import (
	domainnotice "github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
)

type BranchOutNotices interface {
	Set(thread string, value domainnotice.Notice) error
	Get(thread string) (value domainnotice.Notice, found bool, err error)
}
