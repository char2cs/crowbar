package tui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/tui"
)

func TestBoot_Turn(t *testing.T) {
	requested := scripted("read line; read line")
	requested.options.Turn = true
	requested.options.Prompt = "hi"
	ended := requested
	ended.turnEnded = true
	cases := []struct {
		name string
		host fakeHost
		want step.Status
	}{
		{"not requested", scripted("read line"), step.StatusSkip},
		{"reports turn_stop", ended, step.StatusPass},
		{"never reports turn_stop", requested, step.StatusFail},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := statuses(tui.Boot(t.Context(), tc.host))

			assert.Equal(t, tc.want, got["turn"])
		})
	}
}
