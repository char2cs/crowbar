package session

import (
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/route"
	"github.com/char2cs/crowbar/extensions/guest/slot"
)

type Session interface {
	Current() invocation.Call
	Enter(call invocation.Call)
	OnEnter(hook func())
}

func Entering[K comparable, F any](
	calls Session,
	routes map[K]F,
	wrap func(handler F, enter func(invocation.Call)) F,
) (entered map[K]F) {
	entered = make(map[K]F, len(routes))
	for id, handler := range routes {
		entered[id] = wrap(handler, calls.Enter)
	}
	return entered
}

func EnteringAction(
	handler route.ActionFunc,
	enter func(invocation.Call),
) route.ActionFunc {
	return func(
		call invocation.Call,
		values string,
	) (
		result answer.ActionResult,
		err error,
	) {
		enter(call)
		return handler(call, values)
	}
}

func EnteringTool(
	handler route.ToolFunc,
	enter func(invocation.Call),
) route.ToolFunc {
	return func(
		call invocation.Call,
		args string,
	) (
		outcome answer.ToolOutcome,
		err error,
	) {
		enter(call)
		return handler(call, args)
	}
}

func EnteringEvent(
	handler route.EventFunc,
	enter func(invocation.Call),
) route.EventFunc {
	return func(
		call invocation.Call,
		event invocation.Event,
	) error {
		enter(call)
		return handler(call, event)
	}
}

func EnteringSlot(
	handler route.SlotFunc,
	enter func(invocation.Call),
) route.SlotFunc {
	return func(call invocation.Call) (
		items []slot.Item,
		err error,
	) {
		enter(call)
		return handler(call)
	}
}

func EnteringServe(
	handler route.ServeFunc,
	enter func(invocation.Call),
) route.ServeFunc {
	return func(
		call invocation.Call,
		args string,
	) (
		result string,
		err error,
	) {
		enter(call)
		return handler(call, args)
	}
}
