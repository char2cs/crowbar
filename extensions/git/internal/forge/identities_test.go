package forge_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
)

const (
	ghUserCall   = "gh api user"
	configName   = "git config user.name"
	configEmail  = "git config user.email"
	profileURL   = "https://avatars.githubusercontent.com/u/1?v=4"
	profileLogin = "https://avatars.githubusercontent.com/ana?size=48"
)

type identityRig struct {
	exec    *scriptedExec
	fetcher *scriptedFetcher
}

func TestCurrentIdentity(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *identityRig)
		want  forge.Identity
	}{
		{
			name: "gh user with avatar url",
			setup: func(r *identityRig) {
				r.exec.ok(ghUserCall, `{"login":" ana ","name":" Ana B ","avatar_url":"`+profileURL+`"}`)
				r.fetcher.image(profileURL)
			},
			want: forge.Identity{Login: "ana", DisplayName: "Ana B", AvatarURL: imageBase64},
		},
		{
			name: "gh user without avatar url falls back to the login picture",
			setup: func(r *identityRig) {
				r.exec.ok(ghUserCall, `{"login":"ana","name":"Ana"}`)
				r.fetcher.image(profileLogin)
			},
			want: forge.Identity{Login: "ana", DisplayName: "Ana", AvatarURL: imageBase64},
		},
		{
			name: "avatar fetch failure leaves the avatar empty",
			setup: func(r *identityRig) {
				r.exec.ok(ghUserCall, `{"login":"ana","avatar_url":"`+profileURL+`"}`)
				r.fetcher.failures[profileURL] = errors.New("denied")
			},
			want: forge.Identity{Login: "ana"},
		},
		{
			name:  "gh user without login or avatar",
			setup: func(r *identityRig) { r.exec.ok(ghUserCall, `{"name":"Ana"}`) },
			want:  forge.Identity{DisplayName: "Ana"},
		},
		{
			name: "gh signed out falls back to git config",
			setup: func(r *identityRig) {
				r.exec.exit(ghUserCall, "auth")
				r.exec.ok(configName, "Ana Config\n")
				r.exec.ok(configEmail, "ana@example.org\n")
			},
			want: forge.Identity{DisplayName: "Ana Config", Email: "ana@example.org"},
		},
		{
			name: "gh missing falls back to git config",
			setup: func(r *identityRig) {
				r.exec.missing(ghUserCall)
				r.exec.ok(configName, "Ana")
				r.exec.exit(configEmail, "")
			},
			want: forge.Identity{DisplayName: "Ana"},
		},
		{
			name: "invalid gh json falls back to git config",
			setup: func(r *identityRig) {
				r.exec.ok(ghUserCall, "oops")
				r.exec.ok(configName, "Ana")
				r.exec.ok(configEmail, "a@b")
			},
			want: forge.Identity{DisplayName: "Ana", Email: "a@b"},
		},
		{
			name: "nothing known",
			setup: func(r *identityRig) {
				r.exec.exit(ghUserCall, "")
				r.exec.exit(configName, "")
				r.exec.exit(configEmail, "")
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := &identityRig{exec: newScriptedExec(), fetcher: newScriptedFetcher()}
			tc.setup(r)
			identities := forge.NewIdentities(r.exec, forge.NewAvatars(r.fetcher))
			requireEqual(t, identities.Current(repo), tc.want)
		})
	}
}
