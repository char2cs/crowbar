package codex

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

var ErrUnsupportedStep = errors.New("codex: step has no app-server wire")

func New(
	plan script.Script,
	pace Pacer,
	ids Minter,
	sessions Sessions,
) (
	server Server,
	err error,
) {
	if kind, found := unsupportedKind(plan.Steps); found {
		return nil, fmt.Errorf("new server: %q: %w", string(kind), ErrUnsupportedStep)
	}
	return &app{plan: plan, pace: pace, ids: ids, sessions: sessions}, nil
}
