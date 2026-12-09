package forge_test

import "testing"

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
			r := newRig()
			r.githubSignedIn()
			r.exec.ok(ghBranches, tc.out)
			requireEqual(t, r.forge.ProtectedBranches(repo), tc.want)
		})
	}
}
