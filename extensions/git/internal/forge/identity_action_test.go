package forge_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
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
			cwd:  repo,
			setup: func(r *identityRig) {
				r.exec.ok(ghUserCall, `{"login":"octocat","name":"The Octocat","avatar_url":"`+profileURL+`"}`)
				r.fetcher.image(profileURL)
			},
			want: `{"login":"octocat","displayName":"The Octocat","email":"","avatarUrl":"` + imageBase64 + `"}`,
		},
		{
			name: "git config fallback",
			cwd:  repo,
			setup: func(r *identityRig) {
				r.exec.exit(ghUserCall, "auth")
				r.exec.ok(configName, "Ana")
				r.exec.ok(configEmail, "a@b")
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
	r := &identityRig{exec: newScriptedExec(), fetcher: newScriptedFetcher()}
	setup(r)
	identities := forge.NewIdentities(r.exec, forge.NewAvatars(r.fetcher))
	result, err := identities.Actions()[forge.ActionIdentity](invocation.Call{CWD: cwd}, `{"workspace":"w1"}`)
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
