package emission

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/hook"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"
)

type Emitter struct {
	hooks  hook.Hooks
	screen *terminal.Screen
}

func NewEmitter(
	hooks hook.Hooks,
	screen *terminal.Screen,
) Emitter {
	return Emitter{hooks: hooks, screen: screen}
}

func (e Emitter) Emit(
	ctx context.Context,
	event string,
	target string,
	payload payload.Payload,
) hook.Answer {
	body, err := json.Marshal(payload)
	if err != nil {
		e.screen.Line(fmt.Sprintf("[hook %s not sent: %v]", event, err))
		return hook.Answer{}
	}
	reply, err := e.hooks.Fire(ctx, event, target, body)
	if err != nil {
		e.screen.Line(fmt.Sprintf("[hook %s failed: %v]", event, err))
	}
	return hook.ParseAnswer(reply)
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
	var refused hook.HookRefusedError
	switch {
	case err == nil:
		return http.StatusOK
	case errors.As(err, &refused):
		return refused.Status
	default:
		return 0
	}
}
