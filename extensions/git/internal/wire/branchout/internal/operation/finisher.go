package operation

import (
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
)

type finisher struct {
	host *hostoperation.Operation
}

func (f finisher) Succeed() error {
	return f.host.Succeed("")
}

func (f finisher) Fail(reason string) error {
	return f.host.Fail(reason)
}
