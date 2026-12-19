package script

import (
	domainnotice "github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
)

type Notices struct {
	ByThread map[string]domainnotice.Notice
}

func (n Notices) Set(
	thread string,
	notice domainnotice.Notice,
) error {
	n.ByThread[thread] = notice
	return nil
}

func (n Notices) Get(thread string) (
	notice domainnotice.Notice,
	found bool,
	err error,
) {
	notice, found = n.ByThread[thread]
	return notice, found, nil
}
