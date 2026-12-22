package bootstrap_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap"
)

var errBoot = errors.New("boom")

type bootWorld struct {
	steps []string
	fails map[string]error
}

func (w *bootWorld) step(
	name string,
) error {
	w.steps = append(w.steps, name)
	return w.fails[name]
}

func (w *bootWorld) task(
	name string,
) func(context.Context) error {
	return func(context.Context) error {
		return w.step(name)
	}
}

type fakePass struct {
	world *bootWorld
	name  string
}

func (p fakePass) Run(
	context.Context,
) error {
	return p.world.step(p.name)
}

type fakeOperations struct {
	fakePass
}

func (p fakeOperations) Resume(
	context.Context,
) error {
	return p.world.step("resume")
}

func (w *bootWorld) boot() bootstrap.Boot {
	return bootstrap.New(
		fakePass{world: w, name: "leases"},
		fakePass{world: w, name: "moves"},
		fakePass{world: w, name: "placements"},
		fakeOperations{fakePass{world: w, name: "operations"}},
		w.task("extensions"),
		w.task("relay"),
	)
}

func everyStep() []string {
	return []string{"leases", "moves", "placements", "operations", "extensions", "resume", "relay"}
}

func assertBootError(
	t *testing.T,
	err error,
	want string,
) {
	t.Helper()
	if want == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, errBoot)
	assert.Contains(t, err.Error(), want)
}

func TestBootRun(t *testing.T) {
	tests := []struct {
		name    string
		failing string
		cause   error
		wantErr string
	}{
		{name: "every step runs and the pass returns clean"},
		{
			name:    "a failing lease step does not skip later repairs",
			failing: "leases",
			cause:   fmt.Errorf("reconcile: leases: lapse held leases: %w", errBoot),
			wantErr: "reconcile: boot: leases: reconcile: leases: lapse held leases: boom",
		},
		{name: "failing resume still drains the outbox", failing: "resume", cause: errBoot, wantErr: "reconcile: boot: resume: boom"},
		{name: "failing extensions still drain the outbox", failing: "extensions", cause: errBoot, wantErr: "reconcile: boot: extensions: boom"},
		{name: "a failing relay is reported", failing: "relay", cause: errBoot, wantErr: "reconcile: boot: relay: boom"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			world := &bootWorld{fails: map[string]error{tc.failing: tc.cause}}

			err := world.boot().Run(t.Context())

			assert.Equal(t, everyStep(), world.steps)
			assertBootError(t, err, tc.wantErr)
		})
	}
}

func TestBootRunIsRepeatable(t *testing.T) {
	world := &bootWorld{}
	boot := world.boot()

	require.NoError(t, boot.Run(t.Context()))
	require.NoError(t, boot.Run(t.Context()))

	assert.Equal(t, append(everyStep(), everyStep()...), world.steps)
}
