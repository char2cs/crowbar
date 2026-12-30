package locate_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/locate"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

type folders struct {
	keys []string
	err  error
}

func (f folders) List(string) (
	entries []store.Entry,
	err error,
) {
	for _, key := range f.keys {
		entries = append(entries, store.Entry{Spec: record.Spec{Key: key}})
	}
	return entries, f.err
}

type remotes map[string]string

func (r remotes) Run(
	dir string,
	_ ...string,
) (
	result cli.Result,
	err error,
) {
	url, found := r[dir]
	if !found {
		return cli.Result{ExitCode: 2}, nil
	}
	return cli.Result{Stdout: url + "\n"}, nil
}

func finder() locate.Finder {
	return locate.New(
		folders{keys: []string{"repo:/w/api", "repo:/w/api/wt:/x/feat", "repo:/w/web", "repo:/w/local", "notes"}},
		remotes{"/w/api": "git@github.com:acme/api.git", "/w/web": "https://gitlab.com/acme/team/web.git"},
	)
}

func TestAllNamesEveryRepositoryRowOfTheSpace(t *testing.T) {
	found, err := finder().All("s1")
	expect.Equal(t, err, nil)
	expect.Equal(t, found, []locate.Repository{
		{Root: "/w/api", Slug: "acme/api", Host: "github.com", Name: "acme/api", Kind: kind.GitHub},
		{Root: "/w/web", Slug: "acme/team/web", Host: "gitlab.com", Name: "acme/team/web", Kind: kind.GitLab},
		{Root: "/w/local", Kind: kind.None},
	})
}

type namedCase struct {
	name  string
	asked string
	root  string
	says  problem.ErrorKind
}

func (tc namedCase) run(t *testing.T) {
	found, err := finder().Named("s1", tc.asked)
	expect.Equal(t, found.Root, tc.root)
	var told problem.Error
	expect.Equal(t, errors.As(err, &told), tc.says != "")
	expect.Equal(t, told.Kind, tc.says)
}

func TestNamedMatchesTheRemoteOfARow(t *testing.T) {
	cases := []namedCase{
		{"github", "acme/api", "/w/api", ""},
		{"any case", "Acme/API", "/w/api", ""},
		{"gitlab group", "acme/team/web", "/w/web", ""},
		{"not here", "acme/other", "", problem.KindNotFound},
		{"nothing asked", "", "", problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAListingThatFailsIsReported(t *testing.T) {
	boom := errors.New("boom")
	_, err := locate.New(folders{err: boom}, remotes{}).Named("s1", "a/b")
	expect.Equal(t, errors.Is(err, boom), true)
}

func twice() locate.Finder {
	return locate.New(
		folders{keys: []string{"repo:/w/hub", "repo:/w/lab"}},
		remotes{"/w/hub": "git@github.com:acme/api.git", "/w/lab": "git@gitlab.com:acme/api.git"},
	)
}

func TestOneNameAtTwoHostsIsWrittenWithItsHost(t *testing.T) {
	all, err := twice().All("s1")
	expect.Equal(t, err, nil)
	expect.Equal(t, []string{all[0].Name, all[1].Name}, []string{"github.com/acme/api", "gitlab.com/acme/api"})
	found, err := twice().Named("s1", "gitlab.com/acme/api")
	expect.Equal(t, err, nil)
	expect.Equal(t, found.Root, "/w/lab")
}

func TestABareNameAtTwoHostsNamesBoth(t *testing.T) {
	_, err := twice().Named("s1", "acme/api")
	expect.Equal(t, problem.AsError(err), problem.Invalid("acme/api is both github.com/acme/api and gitlab.com/acme/api here. Write it with its host."))
}
