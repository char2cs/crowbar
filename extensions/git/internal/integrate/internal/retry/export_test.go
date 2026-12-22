package retry_test

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/run"
	"github.com/char2cs/crowbar/extensions/git/tests/integration"
)

func newRetrier(w *integration.World) retry.Retrier {
	return retry.New(run.New(w.Deps()))
}
