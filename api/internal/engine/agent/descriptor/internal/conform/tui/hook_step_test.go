package tui_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/tui"
)

func TestBoot_Hooks(t *testing.T) {
	delivered := scripted("read line")
	delivered.records = []live.HookRecord{{Event: "telemetry"}}
	unreadable := delivered
	unreadable.parseErr = errors.New("unreadable")
	cases := []struct {
		name string
		host fakeHost
		want step.Status
	}{
		{"nothing at boot without a turn", scripted("read line"), step.StatusSkip},
		{"delivered and parsed", delivered, step.StatusPass},
		{"unreadable payload", unreadable, step.StatusFail},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := statuses(tui.Boot(t.Context(), tc.host))

			assert.Equal(t, tc.want, got["hooks"])
		})
	}
}
