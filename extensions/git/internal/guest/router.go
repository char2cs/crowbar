package guest

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
)

type Router interface {
	Action(
		id string,
		call invocation.Call,
		values string,
	) (
		result answer.ActionResult,
		err error,
	)
	Tool(
		name string,
		call invocation.Call,
		args string,
	) (
		outcome answer.ToolOutcome,
		err error,
	)
	Event(
		call invocation.Call,
		event invocation.Event,
	) error
	Slot(
		surface string,
		calls []invocation.Call,
	) (items [][]slot.Item)
	Serve(
		key slot.ServeKey,
		call invocation.Call,
		args string,
	) (
		value string,
		err error,
	)
	Migrate(from uint32) error
}
