package forge_test

import "testing"

func TestRepoAvatarsOwnerImage(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(r *rig)
		want    []byte
		wantErr bool
	}{
		{"owner picture", func(r *rig) {
			r.githubSignedIn()
			r.ok(ghOwnerURL, ownerImage+"\n")
			r.image(ownerImage, "img")
		}, []byte("img"), false},
		{"no forge has no picture", func(r *rig) { r.exit(remoteCall) }, nil, false},
		{"owner url failure has no picture", func(r *rig) { r.githubSignedIn(); r.exit(ghOwnerURL) }, nil, false},
		{"fetch failure", func(r *rig) { r.githubSignedIn(); r.ok(ghOwnerURL, ownerImage+"\n") }, nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)
			got, err := r.forge.RepoAvatars().OwnerImage(repo)
			requireEqual(t, err != nil, tc.wantErr)
			requireEqual(t, got, tc.want)
		})
	}
}
