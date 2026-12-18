package script

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
)

type Notices struct {
	ByThread map[string]branchout.Notice
}

func (n Notices) Set(
	thread string,
	notice branchout.Notice,
) error {
	n.ByThread[thread] = notice
	return nil
}

func (n Notices) Get(thread string) (
	notice branchout.Notice,
	found bool,
	err error,
) {
	notice, found = n.ByThread[thread]
	return notice, found, nil
}
