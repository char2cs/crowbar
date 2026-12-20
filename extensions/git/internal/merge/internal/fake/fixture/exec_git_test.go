package fixture_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/fixture"
)

type execCase struct {
	name     string
	args     []string
	wantExit bool
	wantOut  string
}

func (tc execCase) run(t *testing.T) {
	f := fixture.New(t, fake.NewRepo(t))
	result, err := f.Git().Run(f.Parent(), tc.args...)
	if err != nil {
		t.Fatal(err)
	}
	if (result.ExitCode == 0) != tc.wantExit || !strings.Contains(result.Stdout, tc.wantOut) {
		t.Fatalf("result = %+v", result)
	}
}

func TestGitRunsRealGitInTheDirectory(t *testing.T) {
	cases := []execCase{
		{name: "version", args: []string{"--version"}, wantExit: true, wantOut: "git version"},
		{name: "unknown subcommand", args: []string{"no-such-subcommand"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
