package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type Emitter struct {
	hooks  Hooks
	screen *Screen
}

func NewEmitter(
	hooks Hooks,
	screen *Screen,
) Emitter {
	return Emitter{hooks: hooks, screen: screen}
}

func (e Emitter) Emit(
	ctx context.Context,
	event string,
	target string,
	payload Payload,
) Answer {
	body, err := json.Marshal(payload)
	if err != nil {
		e.screen.Line(fmt.Sprintf("[hook %s not sent: %v]", event, err))
		return Answer{}
	}
	reply, err := e.hooks.Fire(ctx, event, target, body)
	if err != nil {
		e.screen.Line(fmt.Sprintf("[hook %s failed: %v]", event, err))
	}
	return ParseAnswer(reply)
}

func (e Emitter) EmitRoute(
	ctx context.Context,
	route string,
	body []byte,
) {
	if _, err := e.hooks.FireRoute(ctx, route, body); err != nil {
		e.screen.Line(fmt.Sprintf("[hook %s failed: %v]", route, err))
	}
}

func (e Emitter) RouteStatus(
	ctx context.Context,
	route string,
	body []byte,
) int {
	_, err := e.hooks.FireRoute(ctx, route, body)
	var refused HookRefusedError
	switch {
	case err == nil:
		return http.StatusOK
	case errors.As(err, &refused):
		return refused.Status
	default:
		return 0
	}
}
