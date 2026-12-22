package junit_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry/junit"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func report(
	cases string,
) string {
	return `<testsuites><testsuite name="linux">` + cases + `</testsuite></testsuites>`
}

func TestRequireRan(t *testing.T) {
	const (
		settings = `<testcase classname="UF-SET-06" name="shell/steady"/>`
		spaces   = `<testcase classname="UF-SPC-01" name="shell/steady"/>`
	)
	tests := []struct {
		name    string
		source  string
		wantErr error
	}{
		{name: "every journey ran", source: report(settings + spaces)},
		{name: "a failed case still ran", source: report(settings + `<testcase classname="UF-SPC-01" name="shell/steady"><failure message="x"/></testcase>`)},
		{name: "a skipped case", source: report(settings + spaces + `<testcase classname="UF-SPC-01" name="api/steady"><skipped/></testcase>`), wantErr: junit.ErrSkippedCase},
		{name: "a missing journey", source: report(settings), wantErr: junit.ErrMissingJourney},
		{name: "a journey that ran on another surface only", source: report(settings + `<testcase classname="UF-SPC-01" name="api/steady"/>`), wantErr: junit.ErrMissingJourney},
		{name: "an empty file", source: "", wantErr: junit.ErrNoCases},
		{name: "a report without cases", source: report(""), wantErr: junit.ErrNoCases},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := junit.RequireRan(strings.NewReader(tc.source), kind.SurfaceShell, []kind.ID{"UF-SET-06", "UF-SPC-01"})
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestRequireRanRejectsBrokenXML(t *testing.T) {
	require.Error(t, junit.RequireRan(strings.NewReader("<testsuites>"), kind.SurfaceShell, nil))
}
