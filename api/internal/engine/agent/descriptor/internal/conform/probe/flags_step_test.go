package probe_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/probe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

func TestFlags(t *testing.T) {
	declared := spawning("cli")
	declared.descriptor.Spawn.ForbidFlags = nil
	declared.descriptor.Spawn.Args = []string{"--documented"}
	cases := []struct {
		name string
		help string
		err  error
		want step.Status
	}{
		{"documented", "--documented", nil, step.StatusPass},
		{"hidden", "nothing", nil, step.StatusWarn},
		{"help fails", "", errors.New("exit status 1"), step.StatusWarn},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			host := declared
			host.output, host.runErr = tc.help, tc.err

			got := probe.Flags(t.Context(), host)

			assert.Equal(t, tc.want, got.Status, got.Detail)
		})
	}
}
