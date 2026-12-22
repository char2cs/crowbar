package conform_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

func TestCLIRun_ACLIThatFailsItsVersionAndHelpProbesIsReportedForBoth(t *testing.T) {
	bin, err := os.Executable()
	require.NoError(t, err)

	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Edit: func(doc string) string {
		return strings.Replace(doc, "cmd: "+bin, "cmd: /bin/false", 1)
	}})

	version := StepNamed(t, report, "version")
	assert.Equal(t, step.StatusFail, version.Status)
	assert.Contains(t, version.Detail, "--version")
	assert.Contains(t, version.Detail, "exit status 1")
	flags := StepNamed(t, report, "flags")
	assert.Equal(t, step.StatusWarn, flags.Status)
	assert.Contains(t, flags.Detail, "--help failed")
	assert.False(t, report.OK())
}
