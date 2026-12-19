package adopt

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
)

type Adder interface {
	Add(req locale.Request) (
		key string,
		err error,
	)
	AddAction(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	)
}

type Finisher interface {
	Finish(
		space locale.Space,
		stored folder.Stored,
		top string,
	) error
}
