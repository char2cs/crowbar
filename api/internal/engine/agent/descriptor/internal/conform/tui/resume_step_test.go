package tui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/tui"
)

func TestResumeUnknown(t *testing.T) {
	undeclared := scripted("exit 1")
	silent := scripted("exit 1")
	silent.resume = "--resume {id}"
	hanging := silent
	hanging.script = "read line"
	cases := []struct {
		name string
		host fakeHost
		want step.Status
	}{
		{"no resume declared", undeclared, step.StatusSkip},
		{"exit without a declared refusal", silent, step.StatusWarn},
		{"keeps running", hanging, step.StatusFail},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tui.ResumeUnknown(t.Context(), tc.host)

			assert.Equal(t, tc.want, got.Status, got.Detail)
		})
	}
}
