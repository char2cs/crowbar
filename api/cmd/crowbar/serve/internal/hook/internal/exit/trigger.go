//go:build testhooks

package exit

import (
	"log/slog"
	"os"
	"strconv"
	"sync/atomic"
)

const (
	killExitCode = 137
	exitAtEnv    = "CROWBAR_TESTHOOKS_EXIT_AT"
)

func New() Controller {
	return armedFromEnv(os.Getenv(exitAtEnv), func() { os.Exit(killExitCode) })
}

func armedFromEnv(
	raw string,
	exit func(),
) (
	armed *trigger,
) {
	armed = &trigger{exit: exit}
	if raw == "" {
		return armed
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 1 {
		slog.Warn("testhooks: exit-at ignored", "env", exitAtEnv, "value", raw)
		return armed
	}
	armed.Arm(Request{Commit: n})
	return armed
}

type trigger struct {
	remaining atomic.Int64
	fact      atomic.Pointer[string]
	exit      func()
}

func (t *trigger) Observe(
	fact string,
) {
	if want := t.fact.Load(); want != nil && *want == fact {
		t.exit()
		return
	}
	if t.remaining.Load() > 0 && t.remaining.Add(-1) == 0 {
		t.exit()
	}
}

func (t *trigger) Arm(
	request Request,
) {
	if request.Commit > 0 {
		t.remaining.Store(request.Commit)
		return
	}
	t.fact.Store(&request.Fact)
}

func (t *trigger) Disarm() {
	t.remaining.Store(0)
	t.fact.Store(nil)
}
