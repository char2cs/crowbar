package risk_test

import (
	"errors"
	"testing"

	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/discard"
)

var errBoom = errors.New("boom")

type defaults map[string]string

func (d defaults) DefaultBranch(repo string) string {
	return d[repo]
}

type defaultCase struct {
	name string
	repo string
	want string
}

func checkDefault(
	t *testing.T,
	tc defaultCase,
) {
	t.Helper()
	deps := wire.NewDeps(wire.Ports{Defaults: defaults{"/work/app": "trunk"}})
	got, err := deps.Repos.DefaultBranch(tc.repo)
	if err != nil || got != tc.want {
		t.Fatalf("default branch = (%q, %v), want (%q, nil)", got, err, tc.want)
	}
}

func TestReposReportTheDefaultBranch(t *testing.T) {
	cases := []defaultCase{
		{"known repository", "/work/app", "trunk"},
		{"unknown repository", "/work/other", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkDefault(t, tc) })
	}
}
