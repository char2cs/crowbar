package provider_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"
)

func TestProtectedLinesAreTrimmedAndBlanksDropped(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want []string
	}{
		{"padding and blanks", "main\n\n  release \r\n\t\ndev", []string{"main", "release", "dev"}},
		{"only blanks", "\n \n", nil},
		{"single", "main", []string{"main"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			r.GithubSignedIn()
			r.Exec.Ok(double.GhBranches, tc.out)
			expect.Equal(t, r.Forge.ProtectedBranches(double.Repo), tc.want)
		})
	}
}
