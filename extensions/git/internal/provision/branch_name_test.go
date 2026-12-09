package provision_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type nameCase struct {
	name     string
	branches []string
	queue    []string
	want     string
	wantKind guest.ErrorKind
}

func (tc nameCase) run(t *testing.T) {
	r := newRig(t)
	for _, branch := range tc.branches {
		r.repo.Git("branch", branch)
	}
	r.names.queue = tc.queue
	result, err := r.service.NewThread(r.call(), `{"where":"new-branch"}`)
	if tc.wantKind != "" {
		requireKind(t, err, tc.wantKind)
		return
	}
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	path := *r.folder(folderOf(t, result)).Spec.Path
	requireEqual(t, r.repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), tc.want)
}

func TestAutomaticBranchName(t *testing.T) {
	cases := []nameCase{
		{name: "first candidate is free", queue: []string{"aaaa1111"}, want: "chat-aaaa1111"},
		{
			name:     "a taken candidate is skipped",
			branches: []string{"chat-aaaa1111"},
			queue:    []string{"aaaa1111", "bbbb2222"},
			want:     "chat-bbbb2222",
		},
		{
			name:     "a prefixed branch with the same tail collides",
			branches: []string{"user/chat-aaaa1111"},
			queue:    []string{"aaaa1111", "bbbb2222"},
			want:     "chat-bbbb2222",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAutomaticBranchNameGivesUpAfterTwentyCollisions(t *testing.T) {
	r := newRig(t)
	r.repo.Git("branch", "chat-same")
	r.names.queue = make([]string, 20)
	for index := range r.names.queue {
		r.names.queue[index] = "same"
	}
	_, err := r.service.NewThread(r.call(), `{"where":"new-branch"}`)
	requireKind(t, err, guest.KindFailed)
	requireEqual(t, len(r.host.Folders.Allocations()), 0)
}
