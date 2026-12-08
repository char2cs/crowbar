package conform_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

func TestBinaryStep_AMissingBinaryStopsAtOnce(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "healthy", edit: func(doc string) string {
		return strings.Replace(doc, "  cmd: /", "  cmd: /nonexistent/", 1)
	}})

	require.Len(t, report.Steps, 1)
	assert.Equal(t, conform.StatusFail, report.Steps[0].Status)
	assert.Equal(t, "binary", report.Steps[0].Name)
	assert.Contains(t, report.Steps[0].Detail, "not installed or not on PATH")
}
