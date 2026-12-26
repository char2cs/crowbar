package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExecuteJudgesAReport(t *testing.T) {
	const ran = `<testcase classname="UF-SET-06" name="shell/steady"/><testcase classname="UF-SPC-01" name="shell/steady"/>`
	suite := func(cases string) string {
		return `<testsuites><testsuite name="linux">` + cases + `</testsuite></testsuites>`
	}
	tests := []struct {
		name   string
		source string
		want   int
		says   string
	}{
		{name: "good", source: suite(ran), want: exitClean},
		{name: "a skipped case", source: suite(ran + `<testcase classname="UF-SPC-01" name="api/steady"><skipped/></testcase>`), want: exitFailure, says: "skipped"},
		{name: "a missing journey", source: suite(`<testcase classname="UF-SET-06" name="shell/steady"/>`), want: exitFailure, says: "UF-SPC-01 on shell"},
		{name: "an empty file", want: exitFailure, says: "no test case"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "app.xml")
			require.NoError(t, os.WriteFile(path, []byte(tc.source), 0o600))
			var stderr bytes.Buffer
			got := execute([]string{"-report", path, "-surface", "shell", "-journeys", "UF-SET-06,UF-SPC-01"}, &stderr)
			require.Equal(t, tc.want, got)
			require.Contains(t, stderr.String(), tc.says)
		})
	}
}

func TestExecuteFailsWithoutAReport(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "no arguments"},
		{name: "unknown flag", args: []string{"-nope"}},
		{name: "missing file", args: []string{"-report", filepath.Join(t.TempDir(), "none.xml"), "-surface", "shell", "-journeys", "UF-SET-06"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, exitFailure, execute(tc.args, &bytes.Buffer{}))
		})
	}
}
