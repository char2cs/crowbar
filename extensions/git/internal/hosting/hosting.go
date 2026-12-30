package hosting

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/guest/codec"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/problem"
	"github.com/char2cs/crowbar/extensions/guest/route"
	"github.com/char2cs/crowbar/extensions/guest/slot"
)

const (
	Interface = "crowbar:forge/hosting"

	unreadable = "the arguments are not the JSON this function takes"
)

type hosting struct {
	deps Deps
}

func New(deps Deps) Service {
	return &hosting{deps: deps}
}

func (h *hosting) Serves() (
	serves map[slot.ServeKey]route.ServeFunc,
) {
	named := map[string]route.ServeFunc{}
	h.reads(named)
	h.writes(named)
	serves = map[slot.ServeKey]route.ServeFunc{}
	for function, handler := range named {
		serves[slot.ServeKey{Interface: Interface, Function: function}] = handler
	}
	return serves
}

func answering[Q any, R any](
	act func(
		space string,
		asked Q,
	) (
		made R,
		err error,
	),
) route.ServeFunc {
	return func(
		call invocation.Call,
		args string,
	) (
		result string,
		err error,
	) {
		var asked Q
		if err = codec.DecodeJSON([]byte(args), &asked); err != nil {
			return "", problem.Invalid(unreadable)
		}
		made, err := act(call.SpaceID, asked)
		if err != nil {
			return "", err
		}
		encoded, err := codec.EncodeJSON(made)
		if err != nil {
			return "", fmt.Errorf("hosting: encode the answer: %w", err)
		}
		return string(encoded), nil
	}
}
