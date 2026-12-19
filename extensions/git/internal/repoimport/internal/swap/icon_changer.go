package swap

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/emblem"
)

type IconChanger interface {
	ChangeIcon(
		space string,
		key string,
		change emblem.IconChange,
	) error
	ChangeIconAction(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	)
}
