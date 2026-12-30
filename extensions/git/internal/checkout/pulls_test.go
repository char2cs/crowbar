package checkout_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout/record"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const checkOutSeven = `{"repository":"acme/api","number":7}`

func (r *rig) checkOut(args string) (made record.Checkout) {
	r.t.Helper()
	result, err := r.serve("check-out-pull-request", args)
	if err != nil {
		r.t.Fatalf("check out: %v", err)
	}
	if err = json.Unmarshal([]byte(result), &made); err != nil {
		r.t.Fatalf("decode %s: %v", result, err)
	}
	return made
}

func TestTwoCheckoutsStandSideBySideAndHoldNoBranch(t *testing.T) {
	r := newRig(t)
	r.hostile()
	first, second := r.checkOut(checkOutSeven), r.checkOut(checkOutSeven)
	expect.Equal(t, first.Path == second.Path, false)
	for _, made := range []record.Checkout{first, second} {
		expect.Equal(t, made.Branch, "feat")
		expect.Equal(t, made.Repository, repository)
		expect.Equal(t, made.Commit, r.pulls[7].Commit)
		content, err := os.ReadFile(filepath.Join(made.Path, "feat.txt"))
		expect.Equal(t, err, nil)
		expect.Equal(t, string(content), "feat")
	}
	r.repo.Git("switch", "--quiet", "-c", "feat", "origin/feat")
	r.repo.Git("switch", "--quiet", "main")
	held, err := r.book.List(space)
	expect.Equal(t, err, nil)
	expect.Equal(t, len(held), 2)
}

func TestNoHookOfTheRepositoryRunsOnCheckout(t *testing.T) {
	r := newRig(t)
	r.hostile()
	r.checkOut(checkOutSeven)
	r.requireNoHookRan()
}

type refusedPull struct {
	name string
	args string
	kind problem.ErrorKind
}

func (tc refusedPull) run(t *testing.T) {
	r := newRig(t)
	r.publishFork(8, "theirs")
	_, err := r.serve("check-out-pull-request", tc.args)
	requireKind(t, err, tc.kind)
	held, listErr := r.book.List(space)
	expect.Equal(t, listErr, nil)
	expect.Equal(t, len(held), 0)
	expect.Equal(t, r.paths, 0)
}

func TestSomePullRequestsAreNeverCheckedOut(t *testing.T) {
	cases := []refusedPull{
		{"from a fork", `{"repository":"acme/api","number":8}`, problem.KindRefused},
		{"unknown repository", `{"repository":"a/b","number":7}`, problem.KindNotFound},
		{"no number", `{"repository":"acme/api"}`, problem.KindInvalid},
		{"no such pull request", `{"repository":"acme/api","number":99}`, problem.KindFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestACheckoutThatCannotBeMadeLeavesNoNote(t *testing.T) {
	r := newRig(t)
	r.repo.Git("push", "--quiet", "origin", ":refs/pull/7/head")
	_, err := r.serve("check-out-pull-request", checkOutSeven)
	requireKind(t, err, problem.KindFailed)
	held, listErr := r.book.List(space)
	expect.Equal(t, listErr, nil)
	expect.Equal(t, len(held), 0)
}

func TestRemoveCheckoutTakesItAndItsContents(t *testing.T) {
	r := newRig(t)
	made := r.checkOut(checkOutSeven)
	expect.Equal(t, os.WriteFile(filepath.Join(made.Path, "scratch"), []byte("x"), 0o600), nil)
	_, err := r.serve("remove-checkout", `{"path":"`+made.Path+`"}`)
	expect.Equal(t, err, nil)
	_, err = os.Stat(made.Path)
	expect.Equal(t, os.IsNotExist(err), true)
	_, held, err := r.book.Find(space, made.Path)
	expect.Equal(t, err, nil)
	expect.Equal(t, held, false)
}

func TestOnlyCheckoutsMadeHereCanBeRemoved(t *testing.T) {
	r := newRig(t)
	_, err := r.serve("remove-checkout", `{"path":"`+r.repo.Dir()+`"}`)
	requireKind(t, err, problem.KindRefused)
	_, err = os.Stat(r.repo.Dir())
	expect.Equal(t, err, nil)
}
