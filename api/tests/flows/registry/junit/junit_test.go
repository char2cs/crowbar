package junit_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry/junit"
	"github.com/char2cs/crowbar/api/tests/flows/registry/result"
)

const junitSource = `<testsuites>
  <testsuite name="linux">
    <testcase classname="UF-THR-03" name="api/steady"/>
    <testcase classname="UF-THR-03" name="shell/shell-restart"><failure message="x"/></testcase>
    <testcase classname="UF-GIT-05" name="cli/steady"><skipped/></testcase>
  </testsuite>
  <testsuite name="macos">
    <testcase classname="UF-THR-03" name="api/steady"><error message="x"/></testcase>
  </testsuite>
</testsuites>`

func TestParseJUnit(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		want    []result.Result
		wantErr error
	}{
		{
			name:   "two suites",
			source: junitSource,
			want: []result.Result{
				{ID: "UF-THR-03", Platform: result.PlatformLinux, Surface: "api", Variant: "steady", Passed: true},
				{ID: "UF-THR-03", Platform: result.PlatformLinux, Surface: "shell", Variant: "shell-restart"},
				{ID: "UF-GIT-05", Platform: result.PlatformLinux, Surface: "cli", Variant: "steady"},
				{ID: "UF-THR-03", Platform: result.PlatformMacOS, Surface: "api", Variant: "steady"},
			},
		},
		{
			name:   "single suite document",
			source: `<testsuite name="macos"><testcase classname="UF-THR-03" name="api/steady"/></testsuite>`,
			want:   []result.Result{{ID: "UF-THR-03", Platform: result.PlatformMacOS, Surface: "api", Variant: "steady", Passed: true}},
		},
		{
			name:    "unknown platform",
			source:  `<testsuites><testsuite name="windows"><testcase classname="UF-THR-03" name="api/steady"/></testsuite></testsuites>`,
			wantErr: result.ErrUnknownPlatform,
		},
		{
			name:    "case name without a variant",
			source:  `<testsuites><testsuite name="linux"><testcase classname="UF-THR-03" name="api"/></testsuite></testsuites>`,
			wantErr: junit.ErrBadCaseName,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := junit.ParseJUnit(strings.NewReader(tc.source))
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestParseJUnitRejectsBrokenXML(t *testing.T) {
	_, err := junit.ParseJUnit(strings.NewReader("<testsuites>"))
	require.Error(t, err)
}
