package identity_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/identity"
)

const (
	ghUserCall   = "gh api user"
	configName   = "git config user.name"
	configEmail  = "git config user.email"
	profileURL   = "https://avatars.githubusercontent.com/u/1?v=4"
	profileLogin = "https://avatars.githubusercontent.com/ana?size=48"
)

type identityRig struct {
	exec    *double.Exec
	fetcher *double.Fetcher
}

func TestCurrentIdentity(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *identityRig)
		want  identity.Identity
	}{
		{
			name: "gh user with avatar url",
			setup: func(r *identityRig) {
				r.exec.Ok(ghUserCall, `{"login":" ana ","name":" Ana B ","avatar_url":"`+profileURL+`"}`)
				r.fetcher.Image(profileURL)
			},
			want: identity.Identity{Login: "ana", DisplayName: "Ana B", AvatarURL: double.ImageBase64},
		},
		{
			name: "gh user without avatar url falls back to the login picture",
			setup: func(r *identityRig) {
				r.exec.Ok(ghUserCall, `{"login":"ana","name":"Ana"}`)
				r.fetcher.Image(profileLogin)
			},
			want: identity.Identity{Login: "ana", DisplayName: "Ana", AvatarURL: double.ImageBase64},
		},
		{
			name: "avatar fetch failure leaves the avatar empty",
			setup: func(r *identityRig) {
				r.exec.Ok(ghUserCall, `{"login":"ana","avatar_url":"`+profileURL+`"}`)
				r.fetcher.Failures[profileURL] = errors.New("denied")
			},
			want: identity.Identity{Login: "ana"},
		},
		{
			name:  "gh user without login or avatar",
			setup: func(r *identityRig) { r.exec.Ok(ghUserCall, `{"name":"Ana"}`) },
			want:  identity.Identity{DisplayName: "Ana"},
		},
		{
			name: "gh signed out falls back to git config",
			setup: func(r *identityRig) {
				r.exec.Exit(ghUserCall, "auth")
				r.exec.Ok(configName, "Ana Config\n")
				r.exec.Ok(configEmail, "ana@example.org\n")
			},
			want: identity.Identity{DisplayName: "Ana Config", Email: "ana@example.org"},
		},
		{
			name: "gh missing falls back to git config",
			setup: func(r *identityRig) {
				r.exec.Missing(ghUserCall)
				r.exec.Ok(configName, "Ana")
				r.exec.Exit(configEmail, "")
			},
			want: identity.Identity{DisplayName: "Ana"},
		},
		{
			name: "invalid gh json falls back to git config",
			setup: func(r *identityRig) {
				r.exec.Ok(ghUserCall, "oops")
				r.exec.Ok(configName, "Ana")
				r.exec.Ok(configEmail, "a@b")
			},
			want: identity.Identity{DisplayName: "Ana", Email: "a@b"},
		},
		{
			name: "nothing known",
			setup: func(r *identityRig) {
				r.exec.Exit(ghUserCall, "")
				r.exec.Exit(configName, "")
				r.exec.Exit(configEmail, "")
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := &identityRig{exec: double.NewExec(), fetcher: double.NewFetcher()}
			tc.setup(r)
			identities := identity.NewIdentities(r.exec, avatar.NewAvatars(r.fetcher))
			expect.Equal(t, identities.Current(double.Repo), tc.want)
		})
	}
}
