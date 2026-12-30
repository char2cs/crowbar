package rest_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/internal/rest"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
)

type item struct {
	Name string `json:"name"`
}

func client(exec *double.Exec) rest.Client {
	return rest.Client{Exec: exec, Site: fault.GitHub(), Cwd: "/repo"}
}

func pageOf(count int) string {
	return "[" + strings.TrimSuffix(strings.Repeat(`{"name":"a"},`, count), ",") + "]"
}

type pagesCase struct {
	name     string
	sizes    []int
	want     int
	complete bool
}

func (tc pagesCase) run(t *testing.T) {
	exec := double.NewExec()
	for index, size := range tc.sizes {
		exec.Ok("gh api repos/a/b/issues?per_page=100&page="+string(rune('1'+index)), pageOf(size))
	}
	found, complete, err := rest.Pages[item](client(exec), "repos/a/b/issues", 2)
	expect.Equal(t, err, nil)
	expect.Equal(t, len(found), tc.want)
	expect.Equal(t, complete, tc.complete)
}

func TestPagesAreReadUntilTheLastOrSaidToBeCut(t *testing.T) {
	cases := []pagesCase{
		{"one short page", []int{2, 0}, 2, true},
		{"two pages", []int{100, 1}, 101, true},
		{"exactly as many as asked for", []int{100, 100, 0}, 200, true},
		{"more than asked for", []int{100, 100, 1}, 201, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestPagesKeepAQueryThatIsThere(t *testing.T) {
	exec := double.NewExec()
	exec.Ok("gh api issues?state=open&per_page=100&page=1", "[]")
	_, complete, err := rest.Pages[item](client(exec), "issues?state=open", rest.MostPages)
	expect.Equal(t, err, nil)
	expect.Equal(t, complete, true)
}
