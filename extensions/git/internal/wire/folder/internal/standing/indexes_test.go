package standing_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/standing"
)

type files struct {
	links   map[string]string
	written map[string]uint64
}

func (f files) Stat(path string) (
	entry port.Entry,
	err error,
) {
	at, found := f.written[path]
	if !found {
		return port.Entry{}, errBoom
	}
	return port.Entry{ModifiedMs: at}, nil
}

func (f files) ReadFile(path string) (
	content []byte,
	err error,
) {
	link, found := f.links[path]
	if !found {
		return nil, errBoom
	}
	return []byte(link), nil
}

type writtenCase struct {
	name     string
	worktree string
	want     uint64
}

func (tc writtenCase) run(disk files) func(t *testing.T) {
	return func(t *testing.T) {
		if got := standing.NewIndexes(disk).Written(tc.worktree); got != tc.want {
			t.Fatalf("written = %d, want %d", got, tc.want)
		}
	}
}

func TestWrittenIsTheTimeOfTheIndexOfTheCheckout(t *testing.T) {
	disk := files{
		links: map[string]string{"/linked/.git": "gitdir: /r/.git/worktrees/linked\n", "/near/tree/.git": "gitdir: ../../r/.git/worktrees/near\n"},
		written: map[string]uint64{
			"/r/.git/worktrees/linked/index": 1, "/r/.git/worktrees/near/index": 2, "/main/.git/index": 3,
		},
	}
	cases := []writtenCase{
		{name: "a linked worktree", worktree: "/linked", want: 1},
		{name: "linked by a relative path", worktree: "/near/tree", want: 2},
		{name: "a main checkout", worktree: "/main", want: 3},
		{name: "no index yet", worktree: "/fresh"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(disk))
	}
}
