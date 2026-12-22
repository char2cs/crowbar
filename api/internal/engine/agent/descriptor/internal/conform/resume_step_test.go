package conform_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

func TestResumeStep_AResumeOfAnUnknownSessionMustEnd(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "resume_hangs"})

	stepValue := StepNamed(t, report, "resume_unknown")

	assert.Equal(t, step.StatusFail, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "still running")
}

func TestResumeStep_ARefusalTheDescriptorDoesNotRecogniseFails(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "resume_unrecognised"})

	stepValue := StepNamed(t, report, "resume_unknown")

	assert.Equal(t, step.StatusFail, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "does not recognise")
}

func TestResumeStep_ARecognisedRefusalPasses(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy"})

	stepValue := StepNamed(t, report, "resume_unknown")

	assert.Equal(t, step.StatusPass, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "exited 1 refusing an unknown session: No conversation found with session ID")
}

func withoutLines(
	doc string,
	prefixes ...string,
) string {
	kept := []string{}
	for _, line := range strings.Split(doc, "\n") {
		if !startsWithAny(strings.TrimSpace(line), prefixes) {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

func startsWithAny(
	text string,
	prefixes []string,
) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool {
		return strings.HasPrefix(text, prefix)
	})
}

func TestResumeStep_ADescriptorWithoutARefusalOnlyWarns(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Edit: func(doc string) string {
		return withoutLines(doc, "refused:")
	}})

	stepValue := StepNamed(t, report, "resume_unknown")

	assert.Equal(t, step.StatusWarn, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "declare session.refused")
}

func TestResumeStep_ADescriptorWithoutAResumeIsSkipped(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Edit: func(doc string) string {
		return withoutLines(doc, "resume:", "refused:", "persists:")
	}})

	stepValue := StepNamed(t, report, "resume_unknown")

	assert.Equal(t, step.StatusSkip, stepValue.Status)
	assert.Equal(t, "the descriptor declares no session.resume", stepValue.Detail)
}
