package forge_test

import (
	"testing"

	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
)

func TestSchedulePollOnView(t *testing.T) {
	merged := `[{"number":4,"state":"MERGED","url":"u","title":"Add","baseRefName":"main","headRefOid":"abc"}]`
	cases := []struct {
		name    string
		setup   func(r *rig)
		want    pr.Answer
		wantErr bool
	}{
		{"open pull request", func(r *rig) {
			r.ok(ghPRList, `[{"number":4,"state":"OPEN","url":"u","title":"Add","baseRefName":"main","headRefOid":"abc"}]`)
		}, answered(&pr.PullRequest{Head: "feature", Status: "open", Base: "main"}), false},
		{"merged pull request", func(r *rig) {
			r.ok(ghPRList, merged)
			r.ok("git merge-base --is-ancestor abc feature", "")
		}, answered(&pr.PullRequest{Head: "feature", Status: "merged", Base: "main"}), false},
		{"no pull request", func(r *rig) { r.ok(ghPRList, "[]") }, answered(nil), false},
		{"lookup failure is no answer", func(r *rig) { r.exit(ghPRList) }, pr.Answer{}, false},
		{"protected lookup failure", func(r *rig) { r.exit(ghBranches) }, pr.Answer{}, true},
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

func TestSchedulePollOnViewReportsAProtectedBranch(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.ok(ghBranches, "feature\n")
	r.ok(ghPRList, "[]")
	got, err := r.forge.Schedule().PollOnView(repo, "feature")
	requireEqual(t, err, nil)
	requireEqual(t, got, pr.Answer{Protected: true, Answered: true})
}

func answered(pull *pr.PullRequest) pr.Answer {
	return pr.Answer{Pull: pull, Answered: true}
}

func TestScheduleSurveyNamesOpenPullsAndProtectedBranches(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.ok(ghBranches, "main\n")
	r.ok(ghOpenList, `[{"number":4,"state":"OPEN","url":"u","title":"Add","headRefName":"feat","baseRefName":"main"}]`)
	got, err := r.forge.Schedule().Survey(repo)
	requireEqual(t, err, nil)
	requireEqual(t, got, pr.Survey{
		Protected: []string{"main"},
		Open:      []pr.PullRequest{{Head: "feat", Base: "main", Status: "open"}},
		Answered:  true,
	})
}

func TestScheduleSurveyReportsALookupFailure(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.ok(ghBranches, "main\n")
	r.exit(ghOpenList)
	_, err := r.forge.Schedule().Survey(repo)
	requireEqual(t, err != nil, true)
}
