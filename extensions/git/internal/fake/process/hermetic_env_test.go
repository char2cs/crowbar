package process_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakeprocess "github.com/char2cs/crowbar/extensions/git/internal/fake/process"
)

func TestHermeticEnvIsolatesProcessesFromTheUser(t *testing.T) {
	home := t.TempDir()
	process := fakeprocess.NewExec(fault.NewFaults(), home)
	cases := []struct {
		name     string
		variable string
		want     string
	}{
		{name: "home is the temp home", variable: "HOME", want: home},
		{name: "global git config is off", variable: "GIT_CONFIG_GLOBAL", want: "/dev/null"},
		{name: "system git config is off", variable: "GIT_CONFIG_NOSYSTEM", want: "1"},
		{name: "prompts are off", variable: "GIT_TERMINAL_PROMPT", want: "0"},
		{name: "locale is fixed", variable: "LC_ALL", want: "C"},
		{name: "author is fixed", variable: "GIT_AUTHOR_EMAIL", want: "test@example.com"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			child, err := process.Run(fakeprocess.Command{Template: "sh", Args: []string{"-c", "printf %s \"$" + tc.variable + "\""}})
			expect.NoError(t, err)
			stdout, _ := child.Output()
			expect.Equal(t, strings.TrimSpace(string(stdout)), tc.want)
		})
	}
}
