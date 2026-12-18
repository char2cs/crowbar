package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
)

type recordedNotices struct {
	ByThread map[string]branchout.Notice
}

func (n recordedNotices) Set(
	thread string,
	notice branchout.Notice,
) error {
	n.ByThread[thread] = notice
	return nil
}

func (n recordedNotices) Get(thread string) (
	notice branchout.Notice,
	found bool,
	err error,
) {
	notice, found = n.ByThread[thread]
	return notice, found, nil
}
