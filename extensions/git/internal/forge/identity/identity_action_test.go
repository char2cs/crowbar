package identity_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/double"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/identity"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func TestIdentityAction(t *testing.T) {
	cases := []struct {
		name  string
		cwd   string
		setup func(r *identityRig)
		want  string
		kind  problem.ErrorKind
	}{
		{
			name: "gh user as the ui reads it",
			cwd:  double.Repo,
			setup: func(r *identityRig) {
				r.exec.Ok(ghUserCall, `{"login":"octocat","name":"The Octocat","avatar_url":"`+profileURL+`"}`)
				r.fetcher.Image(profileURL)
			},
			want: `{"login":"octocat","displayName":"The Octocat","email":"","avatarUrl":"` + double.ImageBase64 + `"}`,
		},
		{
			name: "git config fallback",
			cwd:  double.Repo,
			setup: func(r *identityRig) {
				r.exec.Exit(ghUserCall, "auth")
				r.exec.Ok(configName, "Ana")
				r.exec.Ok(configEmail, "a@b")
			},
			want: `{"login":"","displayName":"Ana","email":"a@b","avatarUrl":""}`,
		},
		{name: "no folder", setup: func(*identityRig) {}, kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runIdentityAction(t, tc.cwd, tc.setup, tc.want, tc.kind)
		})
	}
}

func runIdentityAction(
	t *testing.T,
	cwd string,
	setup func(r *identityRig),
	want string,
	kind problem.ErrorKind,
) {
	t.Helper()
	r := &identityRig{exec: double.NewExec(), fetcher: double.NewFetcher()}
	setup(r)
	identities := identity.NewIdentities(r.exec, avatar.NewSource(r.fetcher))
	result, err := identities.Actions()[identity.ActionIdentity](invocation.Call{CWD: cwd}, `{"workspace":"w1"}`)
	if kind != "" {
		var failure problem.Error
		if !errors.As(err, &failure) || failure.Kind != kind {
			t.Fatalf("error = %v, want kind %s", err, kind)
		}
		return
	}
	if err != nil || result.Value != want {
		t.Fatalf("value = %s (%v), want %s", result.Value, err, want)
	}
}
