package power_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var errBoom = errors.New("boom")

type fakeSwitcher struct {
	steps []string
	fail  error
}

func (f *fakeSwitcher) Enable(
	_ context.Context,
	id extension.ID,
) error {
	f.steps = append(f.steps, "enable "+id.String())
	return f.fail
}

func (f *fakeSwitcher) Disable(
	_ context.Context,
	id extension.ID,
) error {
	f.steps = append(f.steps, "disable "+id.String())
	return f.fail
}

func (f *fakeSwitcher) Restart(
	id extension.ID,
) {
	f.steps = append(f.steps, "restart "+id.String())
}

type command struct {
	name string
	run  func(power.Power, string) error
}

func enable(
	p power.Power,
	id string,
) error {
	return p.Enable(context.Background(), id)
}

func disable(
	p power.Power,
	id string,
) error {
	return p.Disable(context.Background(), id)
}

func restart(
	p power.Power,
	id string,
) error {
	return p.Restart(id)
}

func commands() []command {
	return []command{
		{name: "enable", run: enable},
		{name: "disable", run: disable},
		{name: "restart", run: restart},
	}
}

func TestCommandsReachTheFlow(t *testing.T) {
	t.Parallel()
	for _, tc := range commands() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			switcher := &fakeSwitcher{}

			require.NoError(t, tc.run(power.New(switcher), "demo"))

			assert.Equal(t, []string{tc.name + " demo"}, switcher.steps)
		})
	}
}

type badIDCase struct {
	command
	id string
}

func badIDCases() (
	cases []badIDCase,
) {
	for _, tc := range commands() {
		for _, id := range []string{"", "Bad Id", "9x", "a b"} {
			cases = append(cases, badIDCase{command: tc, id: id})
		}
	}
	return cases
}

func TestCommandsRejectABadID(t *testing.T) {
	t.Parallel()
	for _, tc := range badIDCases() {
		t.Run(tc.name+" "+tc.id, func(t *testing.T) {
			t.Parallel()
			switcher := &fakeSwitcher{}

			err := tc.run(power.New(switcher), tc.id)

			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
			assert.Empty(t, switcher.steps)
		})
	}
}

func TestCommandsReturnTheFlowRefusal(t *testing.T) {
	t.Parallel()
	for _, tc := range commands()[:2] {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			require.ErrorIs(t, tc.run(power.New(&fakeSwitcher{fail: errBoom}), "git"), errBoom)
		})
	}
}
