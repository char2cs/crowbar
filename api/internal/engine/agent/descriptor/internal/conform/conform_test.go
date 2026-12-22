package conform_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

func TestConform_AHealthyCLIPassesEveryStep(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Turn: true})

	assert.Equal(t, map[string]step.Status{
		"binary": "pass", "version": "pass", "flags": "pass", "tui_boot": "pass",
		"hooks": "pass", "turn": "pass", "resume_unknown": "pass",
		"api_serve": "skip",
	}, Statuses(report), "%+v", report.Steps)
	assert.True(t, report.OK())
	assert.Contains(t, StepNamed(t, report, "hooks").Detail, "session_start, user_prompt, turn_stop")
	assert.Contains(t, StepNamed(t, report, "version").Detail, "1.4.2")
}

func TestConform_AStaticErrorRunsNothingLive(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Edit: func(doc string) string {
		return strings.Replace(doc, "hooks_injection:", "hooks_injecton:", 1)
	}})

	require.Len(t, report.Steps, 1)
	assert.Equal(t, "static", report.Steps[0].Name)
	assert.False(t, report.OK())
}

func TestMain(m *testing.M) {
	fakeMain(m)
}
