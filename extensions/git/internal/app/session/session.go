package session

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type Session struct {
	call guest.Call
}

func (s *Session) Current() guest.Call {
	return s.call
}

func (s *Session) Enter(call guest.Call) {
	s.call = call
}

func Entering[F any](
	calls *Session,
	routes map[string]F,
	wrap func(handler F, enter func(guest.Call)) F,
) (entered map[string]F) {
	entered = make(map[string]F, len(routes))
	for id, handler := range routes {
		entered[id] = wrap(handler, calls.Enter)
	}
	return entered
}

func EnteringAction(
	handler guest.ActionFunc,
	enter func(guest.Call),
) guest.ActionFunc {
	return func(
		call guest.Call,
		values string,
	) (
		result guest.ActionResult,
		err error,
	) {
		enter(call)
		return handler(call, values)
	}
}

func EnteringTool(
	handler guest.ToolFunc,
	enter func(guest.Call),
) guest.ToolFunc {
	return func(
		call guest.Call,
		args string,
	) (
		outcome guest.ToolOutcome,
		err error,
	) {
		enter(call)
		return handler(call, args)
	}
}

func EnteringEvent(
	handler guest.EventFunc,
	enter func(guest.Call),
) guest.EventFunc {
	return func(
		call guest.Call,
		event guest.Event,
	) error {
		enter(call)
		return handler(call, event)
	}
}

func EnteringSlot(
	handler guest.SlotFunc,
	enter func(guest.Call),
) guest.SlotFunc {
	return func(call guest.Call) (
		items []guest.SlotItem,
		err error,
	) {
		enter(call)
		return handler(call)
	}
}
