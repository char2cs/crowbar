package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/real"
)

func TestExecuteRejectsAMissingHomeArgument(t *testing.T) {
	var out, errs strings.Builder
	require.Equal(t, exitUsage, execute([]string{"preflight"}, &out, &errs))
	require.Equal(t, usageLine+"\n", errs.String())
	require.Empty(t, out.String())
}

func TestExecuteReportsMissingCredentials(t *testing.T) {
	var out, errs strings.Builder
	require.Equal(t, real.ExitNotRun, execute([]string{"preflight", t.TempDir()}, &out, &errs))
	require.Contains(t, out.String(), "not-run: claude credentials absent")
	require.Empty(t, errs.String())
}
