package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/preview"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spawn"
)

type provisionService struct {
	creator spawn.Creator
	retrier retry.Retrier
	slotter preview.Slotter
}

func (s *provisionService) Retry(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	return s.retrier.Retry(call, raw)
}
