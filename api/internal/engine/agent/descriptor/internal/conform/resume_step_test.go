package conform_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

func TestResumeStep_AResumeOfAnUnknownSessionMustEnd(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "resume_hangs"})

	step := stepNamed(t, report, "resume_unknown")

	assert.Equal(t, conform.StatusFail, step.Status)
	assert.Contains(t, step.Detail, "still running")
}

func TestResumeStep_ARefusalTheDescriptorDoesNotRecogniseFails(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "resume_unrecognised"})

	step := stepNamed(t, report, "resume_unknown")

	assert.Equal(t, conform.StatusFail, step.Status)
	assert.Contains(t, step.Detail, "does not recognise")
}

func TestResumeStep_ARecognisedRefusalPasses(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "healthy"})

	step := stepNamed(t, report, "resume_unknown")

	assert.Equal(t, conform.StatusPass, step.Status)
	assert.Contains(t, step.Detail, "exited 1 refusing an unknown session: No conversation found with session ID")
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
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "healthy", edit: func(doc string) string {
		return withoutLines(doc, "refused:")
	}})

	step := stepNamed(t, report, "resume_unknown")

	assert.Equal(t, conform.StatusWarn, step.Status)
	assert.Contains(t, step.Detail, "declare session.refused")
}

func TestResumeStep_ADescriptorWithoutAResumeIsSkipped(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "healthy", edit: func(doc string) string {
		return withoutLines(doc, "resume:", "refused:", "persists:")
	}})

	step := stepNamed(t, report, "resume_unknown")

	assert.Equal(t, conform.StatusSkip, step.Status)
	assert.Equal(t, "the descriptor declares no session.resume", step.Detail)
}
