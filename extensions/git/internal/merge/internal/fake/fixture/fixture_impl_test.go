package fixture_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/fixture"
)

type commitCase struct {
	name string
	file string
}

func (tc commitCase) run(t *testing.T) {
	f := fixture.New(t, fake.NewRepo(t))
	f.Commit(f.Child(), tc.file, "content\n")
	if !f.Exists(f.Child(), tc.file) {
		t.Fatalf("%s missing after commit", tc.file)
	}
	f.RequireClean(f.Child())
	if f.Exists(f.Parent(), tc.file) {
		t.Fatalf("%s leaked into the parent", tc.file)
	}
}

func TestFixtureCommitsInTheChildWorktree(t *testing.T) {
	cases := []commitCase{
		{name: "top level file", file: "b.txt"},
		{name: "nested file", file: "dir/c.txt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestChildWorkAddsAFile(t *testing.T) {
	f := fixture.New(t, fake.NewRepo(t))
	fixture.ChildWork(f)
	failed := !f.Exists(f.Child(), "b.txt") || f.Service() == nil || f.Git() == nil || f.Files() == nil
	if failed {
		t.Fatal("fixture not wired")
	}
}
