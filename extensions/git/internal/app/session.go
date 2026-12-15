package app

import "github.com/char2cs/crowbar/extensions/git/internal/guest"

type session struct {
	call guest.Call
}

func (s *session) Current() guest.Call {
	return s.call
}

func (s *session) enter(call guest.Call) {
	s.call = call
}

func entering[F any](
	calls *session,
	routes map[string]F,
	wrap func(handler F, enter func(guest.Call)) F,
) (entered map[string]F) {
	entered = make(map[string]F, len(routes))
	for id, handler := range routes {
		entered[id] = wrap(handler, calls.enter)
	}
	return entered
}

func enteringAction(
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

func enteringTool(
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

func enteringEvent(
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

func enteringSlot(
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
