package strategy_test

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/strategy"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/run"
	"github.com/char2cs/crowbar/extensions/git/tests/integration"
)

func newStrategist(w *integration.World) strategy.Strategist {
	return strategy.New(run.New(w.Deps()))
}
