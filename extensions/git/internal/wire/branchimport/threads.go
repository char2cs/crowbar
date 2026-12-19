package branchimport

import (
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type Threads interface {
	Create(spec hostthread.Spec) (
		id string,
		err error,
	)
}
