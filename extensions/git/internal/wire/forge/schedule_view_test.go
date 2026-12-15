package forge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestSchedulePollOnView(t *testing.T) {
	merged := `[{"number":4,"state":"MERGED","url":"u","title":"Add","baseRefName":"main","headRefOid":"abc"}]`
	cases := []struct {
		name    string
		setup   func(r *rig)
		want    *schedule.PullRequest
		wantErr bool
	}{
		{"open pull request", func(r *rig) {
			r.ok(ghPRList, `[{"number":4,"state":"OPEN","url":"u","title":"Add","baseRefName":"main","headRefOid":"abc"}]`)
		}, &schedule.PullRequest{Status: "open", Base: "main"}, false},
		{"merged pull request", func(r *rig) {
			r.ok(ghPRList, merged)
			r.ok("git merge-base --is-ancestor abc feature", "")
		}, &schedule.PullRequest{Status: "merged", Base: "main"}, false},
		{"no pull request", func(r *rig) { r.ok(ghPRList, "[]") }, nil, false},
		{"lookup failure is logged and reports none", func(r *rig) { r.exit(ghPRList) }, nil, false},
		{"protected lookup failure", func(r *rig) { r.exit(ghBranches) }, nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.githubSignedIn()
			tc.setup(r)
			got, err := r.forge.Schedule().PollOnView(repo, "feature")
			requireEqual(t, err != nil, tc.wantErr)
			requireEqual(t, got, tc.want)
		})
	}
}
