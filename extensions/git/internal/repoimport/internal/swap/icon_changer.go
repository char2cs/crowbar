package swap

import (
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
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
