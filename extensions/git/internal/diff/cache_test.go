package diff_test

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
)

const cacheCapacity = 32

type evictionCase struct {
	name string
	ref  string
	want int
}

func (tc evictionCase) run(t *testing.T) {
	git := diff.NewFixedGit(cli.Result{})
	reader := diff.New(git)
	for i := 0; i <= cacheCapacity; i++ {
		if _, err := reader.RangeOutline("/repo", fmt.Sprintf("ref%d", i)); err != nil {
			t.Fatalf("outline %d: %v", i, err)
		}
	}
	before := len(git.Calls())
	if _, err := reader.RangeOutline("/repo", tc.ref); err != nil {
		t.Fatalf("outline: %v", err)
	}
	if got := len(git.Calls()) - before; got != tc.want {
		t.Fatalf("git ran %d times, want %d", got, tc.want)
	}
}

func TestCacheEvictsTheOldestEntryPastItsCapacity(t *testing.T) {
	cases := []evictionCase{
		{name: "newest entry is kept", ref: fmt.Sprintf("ref%d", cacheCapacity), want: 0},
		{name: "oldest entry is read again", ref: "ref0", want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestCacheDoesNotKeepFailedReads(t *testing.T) {
	git := diff.NewFixedGit(cli.Result{ExitCode: 128, Stderr: "bad"})
	reader := diff.New(git)
	for range 2 {
		if _, err := reader.RangeOutline("/repo", "ref"); err == nil {
			t.Fatal("outline succeeded on a failing diff")
		}
	}
	if got := len(git.Calls()); got != 2 {
		t.Fatalf("git ran %d times, want 2", got)
	}
}
