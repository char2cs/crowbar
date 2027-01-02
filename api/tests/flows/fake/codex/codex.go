package codex

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/dispatch"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
)

func New(
	plan fake.Script,
	pace port.Pacer,
	ids port.Minter,
	sessions port.Sessions,
	tools port.Tools,
) (
	server port.Server,
	err error,
) {
	if kind, found := unsupportedKind(plan.Steps); found {
		return nil, fmt.Errorf("new server: %q: %w", string(kind), dispatch.ErrUnsupportedStep)
	}
	return &app{plan: plan, pace: pace, ids: ids, sessions: sessions, tools: tools}, nil
}
