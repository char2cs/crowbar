package setup_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/provisionrig"
)

type nameCase struct {
	name     string
	branches []string
	Queue    []string
	want     string
	wantKind problem.ErrorKind
}

func (tc nameCase) run(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	for _, branch := range tc.branches {
		r.Repo.Git("branch", branch)
	}
	r.Names.Queue = tc.Queue
	result, err := newThread(r, r.Call(), `{"where":"new-branch"}`)
	if tc.wantKind != "" {
		provisionrig.RequireKind(t, err, tc.wantKind)
		return
	}
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	path := *r.Folder(provisionrig.FolderOf(t, result)).Spec.Path
	assertion.RequireEqual(t, r.Repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), tc.want)
}

func TestAutomaticBranchName(t *testing.T) {
	cases := []nameCase{
		{name: "first candidate is free", Queue: []string{"aaaa1111"}, want: "chat-aaaa1111"},
		{
			name:     "a taken candidate is skipped",
			branches: []string{"chat-aaaa1111"},
			Queue:    []string{"aaaa1111", "bbbb2222"},
			want:     "chat-bbbb2222",
		},
		{
			name:     "a prefixed branch with the same tail collides",
			branches: []string{"user/chat-aaaa1111"},
			Queue:    []string{"aaaa1111", "bbbb2222"},
			want:     "chat-bbbb2222",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAutomaticBranchNameGivesUpAfterTwentyCollisions(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Repo.Git("branch", "chat-same")
	r.Names.Queue = make([]string, 20)
	for index := range r.Names.Queue {
		r.Names.Queue[index] = "same"
	}
	_, err := newThread(r, r.Call(), `{"where":"new-branch"}`)
	provisionrig.RequireKind(t, err, problem.KindFailed)
	assertion.RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
}
