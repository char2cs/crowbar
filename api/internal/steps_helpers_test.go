package internal

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/perf"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

func testEnv(
	t *testing.T,
) env {
	t.Helper()
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	return env{
		cfg: rootOpts{clock: newWallClock()}, home: h, address: "unix://" + h.Socket(), crowbarBin: "/bin/crowbar",
		clock: newWallClock(), logger: slog.Default(), perf: perf.New(), gate: http.NotFoundHandler(), migration: migratetest.NoPostOpen(),
	}
}

func stepsThrough(
	t *testing.T,
	last string,
) []step {
	t.Helper()
	all := buildSteps()
	at := slices.IndexFunc(all, func(s step) bool { return s.name == last })
	require.GreaterOrEqual(t, at, 0, last)
	return all[:at+1]
}

var sharedStack struct {
	once  sync.Once
	home  string
	stack *stack
	err   error
}

func TestMain(
	m *testing.M,
) {
	code := m.Run()
	if sharedStack.stack != nil {
		_ = sharedStack.stack.close(context.Background())
	}
	if sharedStack.home != "" {
		_ = os.RemoveAll(sharedStack.home)
	}
	os.Exit(code)
}

func fullLayers(
	t *testing.T,
) layers {
	t.Helper()
	sharedStack.once.Do(func() {
		sharedStack.home, sharedStack.err = os.MkdirTemp("", "internal-steps")
		if sharedStack.err != nil {
			return
		}
		h, err := home.At(sharedStack.home)
		if err != nil {
			sharedStack.err = err
			return
		}
		e := testEnv(t)
		e.home, e.address = h, "unix://"+h.Socket()
		sharedStack.stack, sharedStack.err = openStack(context.Background(), e, buildSteps())
	})
	require.NoError(t, sharedStack.err)
	return sharedStack.stack.layers
}
