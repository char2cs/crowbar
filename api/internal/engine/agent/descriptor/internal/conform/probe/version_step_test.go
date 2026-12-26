package probe_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/probe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

func TestVersion(t *testing.T) {
	cases := []struct {
		name string
		host fakeHost
		want step.Status
	}{
		{"prints its version", fakeHost{output: "cli 1.2.3"}, step.StatusPass},
		{"prints no number", fakeHost{output: "cli dev"}, step.StatusWarn},
		{"fails to run", fakeHost{runErr: errors.New("exit status 1")}, step.StatusFail},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := probe.Version(t.Context(), tc.host)

			assert.Equal(t, tc.want, got.Status, got.Detail)
		})
	}
}
